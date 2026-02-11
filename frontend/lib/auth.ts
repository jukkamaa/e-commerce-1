/**
 * This file stores authentication state in memory.
 * When the page reloads, this state is lost.
 * That is intentional and secure.
 */

export type User = {
    id: string;
    role: string;
    email: string;
};

let accessToken: string | null = null;
let currentUser: User | null = null;

/**
 * Sace access token in memory.
 * This is safe because:
 * - JS memory cannot be accessed by other sites.
 * - token disappears on refresh
 */
export function setAccessToken(token: string) {
    accessToken = token;
}

/**
 * Get access token (used by API client)
 */
export function getAccessToken() {
    return accessToken;
}

/**
 * Save logged-in user info
 */
export function setCurrentUser(user: User) {
    currentUser = user;
}

/**
 * Get logged-in user info
 */
export function getCurrentUser() {
    return currentUser;
}

/**
 * Clear auth state (logout or error)
 */
export function clearAuth() {
    accessToken = null;
    currentUser = null;
}