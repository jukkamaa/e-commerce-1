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
import axios from 'axios';

const api = axios.create({
    baseURL: process.env.NEXT_PUBLIC_API_URL,
    withCredentials: true, // This is critical: Refresh tokens goes with this.
})

export default api;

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


api.interceptors.response.use(

    (response) => response, // If everything is OK, continue

    async (error) => {
        const originalRequest = error.config;

        // Check if error 401 and that the request has not already been retried.
        if (error.response?.status === 401 && !originalRequest._retry) {
            originalRequest._retry = true; // Mark the request so we dont end up in infinite loop.

            try {
                // 1. Call backend refresh endpoint.
                // Notice: backend sets new Access token in JSON and new refresh token in cookie.
                const { data } = await axios.post(
                    `${process.env.NEXT_PUBLIC_API_URL}/auth/refresh`,
                    {},
                    { withCredentials: true }
                );

                // 2. Update new Access Token in global state (if used) or in Authorization header.
                const newAccessToken = data.access_token;

                // 3. Execute original request with new token.
                originalRequest.headers['Authorization'] = `Bearer ${newAccessToken}`;
                return api(originalRequest);
            } catch (refreshError) {
                // If refresh fails (e.g token is expired), redirect to logout
                window.location.href = '/login';
                return Promise.reject(refreshError);
            }
        }

        return Promise.reject(error);
    }
);
