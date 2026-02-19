"use client";

import {
    createContext,
    useContext,
    useState,
    useEffect,
    useCallback,
    useMemo,
    ReactNode,
} from "react";

// Käytetään aiemmin luotua Axios-instanssia, jossa on interceptorit
import api from "@/lib/api";
import { User } from "@/types"; // Käytetään yhteistä tyyppiä

type AuthContextType = {
    user: User | null;
    isLoading: boolean;
    login: (userData: User) => void;
    logout: () => Promise<void>;
    checkUser: () => Promise<void>;
    loginWithToken: (token: string) => Promise<void>;
};

const AuthContext = createContext<AuthContextType | undefined>(undefined);

export function AuthProvider({ children }: { children: ReactNode }) {
    const [user, setUser] = useState<User | null>(null);
    const [isLoading, setIsLoading] = useState(true);

    /**
     * checkUser tarkistaa onko istunto voimassa.
     * Tämä laukaisee api.ts:n interceptorin kautta silent refreshin automaattisesti!
     */
    const checkUser = useCallback(async () => {
        try {
            // Reitti on nyt /api/v1/auth/me (Axios-instanssissa on jo /api/v1 prefiksi)
            const { data } = await api.get("/auth/me");
            setUser(data);
        } catch (error) {
            setUser(null);
        } finally {
            setIsLoading(false);
        }
    }, []);

    /**
     * Tarkistetaan istunto aina kun sovellus käynnistyy (mount).
     * Näin kirjaus säilyy vaikka sivu päivitetään.
     */
    useEffect(() => {
        checkUser();
    }, [checkUser]);

    const login = useCallback((userData: User) => {
        setUser(userData);
    }, []);

    /**
     * Logout kutsuu nyt myös backendiä tyhjentämään refresh_token-evästeen.
     */
    const logout = useCallback(async () => {
        try {
            await api.post("/auth/logout");
        } finally {
            setUser(null);
            window.location.href = "/login";
        }
    }, []);

    const loginWithToken = useCallback(async (token: string) => {
        // Asetetaan token suoraan instanssiin
        api.defaults.headers.common['Authorization'] = `Bearer ${token}`;
        await checkUser();
    }, [checkUser]);

    const value = useMemo(() => ({
        user,
        isLoading,
        login,
        logout,
        checkUser,
        loginWithToken,
    }), [user, isLoading, login, logout, checkUser, loginWithToken]);

    return (
        <AuthContext.Provider value={value}>
            {children}
        </AuthContext.Provider>
    );
}

export function useAuth() {
    const context = useContext(AuthContext);
    if (!context) {
        throw new Error("useAuth must be used inside AuthProvider");
    }
    return context;
}