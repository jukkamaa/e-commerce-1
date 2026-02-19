import axios from 'axios';

/**
 * Axios instance 'api' is used for CLIENT-SIDE requests.
 * It handles Silent Refresh automatically via interceptors.
 */
const api = axios.create({
    // Important: Use the /api/v1 prefix to match your Go router
    baseURL: `${process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080'}/api/v1`,
    withCredentials: true,
});

export default api;

/**
 * apiFetch is used for SERVER-SIDE requests in Next.js Server Components.
 * Note: Interceptors do NOT work here. You must pass the token manually 
 * from cookies in your Page/Component.
 */
const API_BASE_URL = `${process.env.INTERNAL_API_URL || process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080'}/api/v1`;

export async function apiFetch(
    path: string,
    options: RequestInit = {},
    accessToken?: string
) {
    return fetch(`${API_BASE_URL}${path}`, {
        ...options,
        credentials: "include", // Essential for sending refresh cookies
        headers: {
            "Content-Type": "application/json",
            ...(accessToken ? { Authorization: `Bearer ${accessToken}` } : {}),
            ...options.headers,
        }
    });
}

/**
 * Axios Response Interceptor
 * Principle: Catch 401, refresh token, and retry original request.
 */
api.interceptors.response.use(
    (response) => response,
    async (error) => {
        const originalRequest = error.config;

        // If 401 Unauthorized and not yet retried...
        if (error.response?.status === 401 && !originalRequest._retry) {
            originalRequest._retry = true;

            try {
                // 1. Call the refresh endpoint using the /api/v1 prefix
                const { data } = await axios.post(
                    `${process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080'}/api/v1/auth/refresh`,
                    {},
                    { withCredentials: true }
                );

                const newAccessToken = data.access_token;

                // 2. Elite fix: Update the default header for future requests
                api.defaults.headers.common['Authorization'] = `Bearer ${newAccessToken}`;

                // 3. Retry original request with new token
                originalRequest.headers['Authorization'] = `Bearer ${newAccessToken}`;
                return api(originalRequest);
            } catch (refreshError) {
                // If refresh fails, clear session and redirect
                if (typeof window !== 'undefined') {
                    window.location.href = '/login';
                }
                return Promise.reject(refreshError);
            }
        }
        return Promise.reject(error);
    }
);