package service

import (
	"context" // Context for DB calls.
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time" // Token expiry durations.

	"ecommerce/internal/config" // Config for JWT secrets.
	"ecommerce/internal/domain" // Domain User type.
	"ecommerce/internal/repo"   // Repo interfaces/sentinels.
	"ecommerce/internal/util"   // Password hashing + token utils.

	"github.com/golang-jwt/jwt/v5" // JWT creation & validation.
	"github.com/google/uuid"
)

// AuthService implements register/login/refresh/logout.
// Principle: handlers only translate HTTP <-> service calls; service owns the logic.
type AuthService struct {
	cfg    config.Config   // Contains JWT secrets etc.
	users  *repo.UserRepo  // User repository to read/write users.
	tokens *repo.TokenRepo // Token repository to store refresh token hashes.
}

// NewAuthService constructs AuthService.
func NewAuthService(cfg config.Config, users *repo.UserRepo, tokens *repo.TokenRepo) *AuthService {
	return &AuthService{cfg: cfg, users: users, tokens: tokens} // Save dependencies.
}

// AuthResult represents what login/register returns to HTTP layer.
type AuthResult struct {
	AccessToken  string // JWT access token for Authorization header.
	RefreshToken string // Raw refresh token (to be stored as httpOnly cookie).
	UserID       string // User id.
	Role         string // User role.
	MFAPending   bool   // True if user has 2FA enabled and needs to verify code.
	MFAToken     string // Short-lived token used to complete 2FA verification.
}

// --- REGISTER ---

// Register creates a user and returns tokens.
// Principle: hash password, store user, then issue tokens.
func (s *AuthService) Register(ctx context.Context, email string, password string) (*AuthResult, error) {

	// Validate inpurt early (fail fast: checking first so we don't waste resources).
	// If email or password is not valid -> return error.
	if !util.IsValidEmail(email) || !util.IsValidPassword(password) {
		return nil, ErrValidation
	}

	// Hash password using bcrypt.
	pwHash, err := util.HashPassword(password) // Convert password to secure hash.
	if err != nil {                            // If hashing fails, return.
		return nil, err
	}

	// Create user in DB with default role "user".
	userID, err := s.users.Create(ctx, email, &pwHash, "user") // Insert into users.

	// If email already exists (unique violation), error will propagate.
	if err != nil {

		// Map DB unique violation to a clean service error
		if repo.IsUniqueViolation(err) {
			return nil, ErrEmailAlreadyExists
		}
		return nil, err
	}

	// Issue tokens for immediate login after registration.
	return s.issueTokens(ctx, userID, "user") // Create JWT + refresh token.
}

// --- LOGIN ---

// Login verifies credentials and returns tokens.
// Principle: find user by email, compare bcrypt hash, issue tokens.
func (s *AuthService) Login(ctx context.Context, email string, password string) (*AuthResult, error) {

	// Validate inpurt early (fail fast: checking first so we don't waste resources).
	// If email or password is not valid -> return error.
	if !util.IsValidEmail(email) || password == "" {
		return nil, ErrValidation
	}

	u, err := s.users.GetByEmail(ctx, email) // Load user by email.
	if err != nil {                          // If user not found or DB error.
		return nil, ErrInvalidCredentials // do not reveal whether email exists
	}

	// If password_hash is nil, user might be OAuth-only (no password set).
	if u.PasswordHash == nil { // If no password exists...
		return nil, ErrInvalidCredentials
	}

	// Verify password matches hash.
	if err := util.CheckPassword(*u.PasswordHash, password); err != nil { // Compare bcrypt hash vs plain.
		return nil, ErrInvalidCredentials
	}

	// If ok, check 2FA status.
	if u.TOTPEnabled {
		mfaToken, err := s.newMFAPendingToken(u.ID)
		if err != nil {
			return nil, err
		}
		return &AuthResult{
			MFAPending: true,
			MFAToken:   mfaToken,
			UserID:     u.ID,
			Role:       u.Role,
		}, nil
	}

	// If ok, issue tokens.
	return s.issueTokens(ctx, u.ID, u.Role)
}

// --- LOGOUT ---

// Logout revokes a refresh token (if present).
// Principle: logging out deletes the "membership card" from DB so it can't refresh.
func (s *AuthService) Logout(ctx context.Context, rawRefreshToken string) error {
	hash := util.HashToken(rawRefreshToken) // Hash raw token to locate DB record.

	id, _, _, err := s.tokens.FindActiveByHash(ctx, hash) // Find active token record.
	if err != nil {                                       // If already invalid, we can treat as success (idempotent) or return error.
		return err
	}

	return s.tokens.Revoke(ctx, id) // Mark as revoked.
}

// issueTokens creates an access JWT + refresh token record in DB.
// Principle: central token issuing function used by register / login / refresh.
/*func (s *AuthService) issueTokens(ctx context.Context, userID string, role string) (*AuthResult, error) {

	// --- Access token JWT ---
	accessToken, err := s.newAccessJWT(userID, role) // Create signed JWT.

	if err != nil {
		return nil, err
	}

	// -- Refresh token (random string) ---
	rawRefresh, err := util.NewRefreshToken() // Create cryptographically random token.

	if err != nil {
		return nil, err
	}

	refreshHash := util.HashToken(rawRefresh) // Hash before storing to DB.

	// Refresh expiry: e.g. 7 days for dev.
	expiresAt := time.Now().Add(7 * 24 * time.Hour) // Compute expiry timestamp.

	// Insert refresh token hash into DB.
	_, err = s.tokens.Create(ctx, userID, refreshHash, expiresAt, nil) // Store token hash.

	if err != nil {
		return nil, err
	}

	return &AuthResult{
		AccessToken:  accessToken, // Return access token to client.
		RefreshToken: rawRefresh,  // Return refresh token to be set in httpOnly cookie.
		UserID:       userID,      // Return user id.
		Role:         role,        // Return role.
	}, nil
}*/

// newAccessJWT builds and signs a JWT
// Principle: JWT contains user_id + role; server signs it so it can't be forged.
func (s *AuthService) newAccessJWT(userID string, role string) (string, error) {

	now := time.Now() // Current time.
	jti := uuid.New().String()

	// JWT claims are like a "sealed envelope" that carries info (sub, exp, role, jti)
	claims := jwt.MapClaims{
		"sub":  userID,
		"role": role,                             // Custom claim for RBAC later.
		"iat":  now.Unix(),                       // Issued at.
		"exp":  now.Add(30 * time.Minute).Unix(), // Expires in 30 minutes.
		"jti":  jti,                              // Unique identifier for revocation.
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims) // Create token using HS256 algorithm.
	return token.SignedString([]byte(s.cfg.JWTAccessSecret))   // Sign token with secret and return string.
}

// issueTokensWithRefreshID creates tokens and also returns the DB row id for the refresh token.
// Principle: needed for rotation linking (old.replaced_by = newID).
func (s *AuthService) issueTokensWithRefreshID(ctx context.Context, userID string, role string) (*AuthResult, string, error) {
	accessToken, err := s.newAccessJWT(userID, role)
	if err != nil {
		return nil, "", err
	}

	rawRefresh, err := util.NewRefreshToken()
	if err != nil {
		return nil, "", err
	}

	refreshHash := util.HashToken(rawRefresh)
	expiresAt := time.Now().Add(7 * 24 * time.Hour)

	newRefreshRowID, err := s.tokens.Create(ctx, userID, refreshHash, expiresAt, nil)
	if err != nil {
		return nil, "", err
	}

	return &AuthResult{
		AccessToken:  accessToken,
		RefreshToken: rawRefresh,
		UserID:       userID,
		Role:         role,
	}, newRefreshRowID, nil
}

// issueTokens is a convenience wrapper when you don't need refresh row id.
func (s *AuthService) issueTokens(ctx context.Context, userID string, role string) (*AuthResult, error) {
	res, _, err := s.issueTokensWithRefreshID(ctx, userID, role)
	return res, err
}

// Refresh rotates refresh token properly and returns new tokens.
// Principle: 1) validate old refresh token, 2) issue new token, 3) revoke old token and link to new token.
func (s *AuthService) Refresh(ctx context.Context, rawRefreshToken string) (*AuthResult, error) {

	if rawRefreshToken == "" {
		return nil, ErrUnauthorized
	}

	// 1. Find token by hash (including revoked ones)
	oldHash := util.HashToken(rawRefreshToken)
	tokenRecord, err := s.tokens.FindByHash(ctx, oldHash)
	if err != nil {
		return nil, ErrUnauthorized // Token not found at all
	}

	// 2. REUSE DETECTION: If token is already revoked, it's a security incident.
	if tokenRecord.RevokedAt != nil {
		// Log this event (in a real app, use structured logging)
		// fmt.Printf("SECURITY ALERT: Reuse of revoked token %s for user %s. Revoking all sessions.\n", tokenRecord.ID, tokenRecord.UserID)

		// Revoke ALL sessions for this user.
		_ = s.tokens.RevokeAllForUser(ctx, tokenRecord.UserID)

		return nil, ErrUnauthorized // Return generic error to client
	}

	// 3. Check expiration
	if time.Now().After(tokenRecord.ExpiresAt) {
		return nil, ErrUnauthorized
	}

	// 4. Get User details for new token issuance
	u, err := s.users.GetByID(ctx, tokenRecord.UserID)
	if err != nil {
		return nil, err
	}

	// 5. Issue new tokens
	res, newID, err := s.issueTokensWithRefreshID(ctx, u.ID, u.Role)
	if err != nil {
		return nil, err
	}

	// 6. Rotate: Revoke old token and link to new one
	if err := s.tokens.RevokeAndRotate(ctx, tokenRecord.ID, newID); err != nil {
		return nil, err
	}

	return res, nil
}

func (s *AuthService) GetUser(ctx context.Context, id string) (*domain.User, error) {
	return s.users.GetByID(ctx, id)
}

// --- EMAIL FLOWS ---

// ForgotPassword generates a reset token and sends an email.
func (s *AuthService) ForgotPassword(ctx context.Context, email string, mailService MailService) error {
	user, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		return nil
	}

	b := make([]byte, 32)
	_, err = rand.Read(b)
	if err != nil {
		return err
	}
	rawToken := hex.EncodeToString(b)
	hash := sha256.Sum256([]byte(rawToken))
	tokenHash := hex.EncodeToString(hash[:])
	expiresAt := time.Now().Add(15 * time.Minute)

	err = s.users.StorePasswordResetToken(ctx, user.ID, tokenHash, expiresAt)
	if err != nil {
		return err
	}

	return mailService.SendPasswordResetEmail(email, rawToken)
}

// ResetPassword valides token and sets new password.
func (s *AuthService) ResetPassword(ctx context.Context, token, newPassword string) error {
	hash := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(hash[:])
	userID, err := s.users.GetUserIDByResetToken(ctx, tokenHash)
	if err != nil {
		return fmt.Errorf("invalid or expired token")
	}

	pwHash, err := util.HashPassword(newPassword)
	if err != nil {
		return err
	}

	return s.users.UpdatePassword(ctx, userID, pwHash)
}

// SendVerificationEmail generates a verification token and sends an email.
func (s *AuthService) SendVerificationEmail(ctx context.Context, userID, email string, mailService MailService) error {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		return err
	}
	rawToken := hex.EncodeToString(b)
	hash := sha256.Sum256([]byte(rawToken))
	tokenHash := hex.EncodeToString(hash[:])

	expiresAt := time.Now().Add(24 * time.Hour)
	err = s.users.StoreEmailVerificationToken(ctx, userID, tokenHash, expiresAt)
	if err != nil {
		return err
	}

	return mailService.SendVerificationEmail(email, rawToken)
}

// VerifyEmail marks user as verified via token.
func (s *AuthService) VerifyEmail(ctx context.Context, token string) error {
	hash := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(hash[:])
	return s.users.VerifyEmail(ctx, tokenHash)
}

// BlacklistAccessToken parses a valid access token and adds its JTI to the revocation list.
func (s *AuthService) BlacklistAccessToken(ctx context.Context, tokenStr string) error {
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
		if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, jwt.ErrTokenSignatureInvalid
		}
		return []byte(s.cfg.JWTAccessSecret), nil
	})
	if err != nil || token == nil || !token.Valid {
		// If signature is invalid or parsing fails, we don't blacklist.
		return nil
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil
	}

	jti, _ := claims["jti"].(string)
	expVal, _ := claims["exp"].(float64)
	if jti == "" || expVal == 0 {
		return nil
	}

	expiresAt := time.Unix(int64(expVal), 0)
	if time.Now().After(expiresAt) {
		// Token is already expired, no need to blacklist.
		return nil
	}

	return s.tokens.BlacklistAccessToken(ctx, jti, expiresAt)
}

// newMFAPendingToken builds and signs a short-lived token for MFA verification
func (s *AuthService) newMFAPendingToken(userID string) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"sub":         userID,
		"mfa_pending": true,
		"iat":         now.Unix(),
		"exp":         now.Add(5 * time.Minute).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.cfg.JWTAccessSecret))
}

func (s *AuthService) getTOTPEncryptionKey() []byte {
	keyStr := s.cfg.TOTPEncryptionKey
	if keyStr == "" {
		hash := sha256.Sum256([]byte(s.cfg.JWTAccessSecret))
		return hash[:]
	}
	hash := sha256.Sum256([]byte(keyStr))
	return hash[:]
}

// VerifyMFA checks the short-lived MFA token and the TOTP code to complete login.
func (s *AuthService) VerifyMFA(ctx context.Context, mfaToken string, code string) (*AuthResult, error) {
	token, err := jwt.Parse(mfaToken, func(t *jwt.Token) (any, error) {
		if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, jwt.ErrTokenSignatureInvalid
		}
		return []byte(s.cfg.JWTAccessSecret), nil
	})
	if err != nil || token == nil || !token.Valid {
		return nil, ErrUnauthorized
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, ErrUnauthorized
	}

	mfaPending, _ := claims["mfa_pending"].(bool)
	userID, _ := claims["sub"].(string)
	if !mfaPending || userID == "" {
		return nil, ErrUnauthorized
	}

	u, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	encryptedSecret, enabled, err := s.users.GetTOTPState(ctx, userID)
	if err != nil {
		return nil, err
	}

	if !enabled || encryptedSecret == nil {
		return nil, ErrUnauthorized
	}

	secret, err := util.Decrypt(*encryptedSecret, s.getTOTPEncryptionKey())
	if err != nil {
		return nil, err
	}

	if !util.VerifyTOTPCode(secret, code) {
		return nil, ErrInvalidCredentials
	}

	return s.issueTokens(ctx, u.ID, u.Role)
}

// Setup2FA generates a new TOTP secret for the user, encrypts it, and returns the secret & URI.
func (s *AuthService) Setup2FA(ctx context.Context, userID string, userEmail string) (string, string, error) {
	secret, err := util.GenerateTOTPSecret()
	if err != nil {
		return "", "", err
	}

	encryptedSecret, err := util.Encrypt(secret, s.getTOTPEncryptionKey())
	if err != nil {
		return "", "", err
	}

	err = s.users.UpdateTOTPSecret(ctx, userID, &encryptedSecret)
	if err != nil {
		return "", "", err
	}

	otpauthURL := fmt.Sprintf("otpauth://totp/I-Love-Shopping:%s?secret=%s&issuer=I-Love-Shopping", userEmail, secret)
	return secret, otpauthURL, nil
}

// Confirm2FA verifies the pending secret code and sets totp_enabled to true.
func (s *AuthService) Confirm2FA(ctx context.Context, userID string, code string) error {
	encryptedSecret, _, err := s.users.GetTOTPState(ctx, userID)
	if err != nil {
		return err
	}

	if encryptedSecret == nil {
		return fmt.Errorf("2FA setup not initialized")
	}

	secret, err := util.Decrypt(*encryptedSecret, s.getTOTPEncryptionKey())
	if err != nil {
		return err
	}

	if !util.VerifyTOTPCode(secret, code) {
		return fmt.Errorf("invalid verification code")
	}

	return s.users.UpdateTOTPEnabled(ctx, userID, true)
}

// Disable2FA validates user password and disables 2FA.
func (s *AuthService) Disable2FA(ctx context.Context, userID string, password string) error {
	u, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	// For security, fetch user by email to compare password_hash.
	userWithHash, err := s.users.GetByEmail(ctx, u.Email)
	if err != nil {
		return err
	}

	if userWithHash.PasswordHash == nil {
		return ErrInvalidCredentials
	}

	if err := util.CheckPassword(*userWithHash.PasswordHash, password); err != nil {
		return ErrInvalidCredentials
	}

	err = s.users.UpdateTOTPSecret(ctx, userID, nil)
	if err != nil {
		return err
	}

	return s.users.UpdateTOTPEnabled(ctx, userID, false)
}
