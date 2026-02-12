"use client"

/**
 * React Context allows us to share authentication state
 * across the entire application without passing props manually.
 */

import {
    createContext,
    useContext,
    useState,
    useEffect,
    useCallback,
    useMemo,
    ReactNode,
} from "react";

import { apiFetch } from "@/lib/api";

/**
 * User type describes the authenticated user object
 */
type User = {
    id: string;
    role: string;
    email: string;
};

/**
 * AuthContextType defines what values our context exposes.
 */
type AuthContextType = {
    user: User | null;
    accessToken: string | null;
    loginWithToken: (token: string) => Promise<void>;
    logout: () => void;
};

/**
 * Create the actual context object.
 * We initialize with undefined so we can detect misuse.
 */
const AuthContext = createContext<AuthContextType | undefined>(undefined);

/**
 * AuthProvider wraps the entire application.
 * It stores authentication state and exposes helper functions.
 */
export function AuthProvider({ children }: { children: ReactNode }) {

    /**
     * user = currently authenticated user
     */
    const [user, setUser] = useState<User | null>(null);

    /**
     * accessToken = JWT stored in memory only.
     */
    const [accessToken, setAccessToken] = useState<string | null>(null);


    /**
     * loginWithToken is called after OAuth redirect.
     * it:
     * 1) stores token
     * 2) fetches /me
     * 3) stores user
     */
    const loginWithToken = useCallback(async (token: string) => {
        setAccessToken(token);

        const res = await apiFetch("/me", {}, token);

        if (!res.ok) {
            throw new Error("Failed to fetch user");
        }

        const userData = await res.json();
        setUser(userData);
    }, []);

    /**
     * logout clears memory state.
     * (Refresh cookie invalidation can be added later)
     */
    const logout = useCallback(() => {
        setAccessToken(null);
        setUser(null);
    }, []);

    const value = useMemo(() => ({
        user,
        accessToken,
        loginWithToken,
        logout,
    }), [user, accessToken, loginWithToken, logout]);

    /**
     * Return provider wrapping children.
     */
    return (
        <AuthContext.Provider value={value}>
        {children}
        </AuthContext.Provider>
    );
    }


/**
 * Custom hook for easier usage.
 */
export function useAuth() {
    const context = useContext(AuthContext);

    if (!context) {
        throw new Error("useAuth must be used inside AuthProvider");
    }

    return context;
}