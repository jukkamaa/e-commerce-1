"use client"

/**
 * This page is rendered when backend redirects user here:
 * /auth/callback?access_token=XYZ
 */

import { useEffect, useState, useRef } from "react";
import { useRouter, useSearchParams } from "next/navigation";

import { apiFetch } from "@/lib/api";
import {
    setAccessToken,
    setCurrentUser,
    clearAuth,
} from "@/lib/auth";

export default function AuthCallbackPage() {
    /**
     * Router is used to redirect user after login.
     */
    const router = useRouter();

    /**
     * searchParams lets us read query parameters from URL.
     * Example: ?access_token=abc
     */
    const searchParams = useSearchParams();

    /**
     * UI state: loading / error
     */
    const [error, setError] = useState<string | null>(null);

    const processedRef = useRef(false);

    useEffect(() => {
        if (processedRef.current) return;
        processedRef.current = true;

        /**
         * This function run ONCE when page loads.
         * Perfect place to handle OAuth callback.
         */
        async function handleCallback() {
            /**
             * Read access_token from URL.
             */
            const token = searchParams.get("access_token");

            /**
             * If token is missing, something went wrong.
             */
            if(!token) {
                setError("Missing access token");
                return;
            }

            /**
             * Store token in memory
             */
            setAccessToken(token);

            /**
             * Call backend to fetch current user.
             * This verifies token and gets user data.
             */
            const res = await apiFetch("/me", {}, token);

            if(!res.ok) {
                /**
                 * If token is invalid or expired,
                 * clear auth and show error.
                 */
                clearAuth();
                setError("Failed to fetch user");
                return;
            }

            /**
             * Parse JSON response
             */
            const user = await res.json();

            /**
             * Save user info in memory
             */
            setCurrentUser(user);

            /**
             * Redirect user to dashboard
             */
            //router.replace("/dashboard");
            router.replace("/")
        }

        handleCallback();
    }, [searchParams, router]);

    /**
     * Simple UI while login is being processed.
     */
    if (error) {
        return <div>Login failed: {error}</div>;
    }

    return <div>Signing you in ...</div>;
}