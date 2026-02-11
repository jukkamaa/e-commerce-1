/**
 * This file is responsible for talking to the backend API.
 * It knows:
 * - backend base URL.
 * - how to attach Authorization headers.
 * - how to send cookies (important for refresh tokens)
 * 
 * Analogy of the logic:
 * This is like a phone application, which:
 * - knows phone number (API_URL)
 * - knows who is calling (Authorization)
 * - sends id-card (cookies)
 */

const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

/**
 * apiFetch is a small wrapper around fetch().
 * It adds:
 * - Authorization header if access token exists.
 * - credentials: "include" so cookies are sent.
 */

export async function apiFetch(
    path: string,
    options: RequestInit = {},
    accessToken?: string
) {
    return fetch(`${API_BASE_URL}${path}`, {
        ...options,

        /**
         * credentials: "include" is CRITICAL.
         * Without this:
         * - refresh_token cookie is NOT sent
         * - refresh endpoint will fail
         */
        credentials: "include",

        headers: {
            "Content-Type": "application/json",

            /**
             * If we have access token, attach it.
             * This is how protected endpoints know who we are.
             */
            ...(accessToken
                ? { Authorization: `Bearer ${accessToken}` }
                : {}),

            ...options.headers,
        }
    })
}