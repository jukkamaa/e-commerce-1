import axios from 'axios';

/**
 * Axios instance 'api' is used for CLIENT-SIDE requests.
 * It handles Silent Refresh automatically via interceptors.
 */
const api = axios.create({
    // Important: Use the /api/v1 prefix to match your Go router (routed via next rewrite proxy)
    baseURL: '/api/v1',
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

let isRefreshing = false;
let failedQueue: Array<{ resolve: (token: string) => void; reject: (error: any) => void }> = [];

const processQueue = (error: any, token: string | null = null) => {
    failedQueue.forEach((prom) => {
        if (error) {
            prom.reject(error);
        } else {
            prom.resolve(token as string);
        }
    });

    failedQueue = [];
};

/**
 * Axios Response Interceptor
 * Principle: Catch 401, refresh token, and retry original request.
 */
api.interceptors.response.use(
    (response) => response,
    async (error) => {
        const originalRequest = error.config;

        // If 401 Unauthorized, not yet retried, and the request is NOT the refresh endpoint...
        if (error.response?.status === 401 && !originalRequest._retry && originalRequest.url !== '/auth/refresh') {
            
            if (isRefreshing) {
                // If a refresh is already in progress, put this request in a queue.
                // It will wait until the refresh completes and then retry.
                return new Promise(function (resolve, reject) {
                    failedQueue.push({ resolve, reject });
                })
                    .then((token) => {
                        originalRequest.headers['Authorization'] = 'Bearer ' + token;
                        return api(originalRequest);
                    })
                    .catch((err) => {
                        return Promise.reject(err);
                    });
            }

            originalRequest._retry = true;
            isRefreshing = true;

            try {
                // 1. Call the refresh endpoint using the /api/v1 prefix implicitly
                const { data } = await axios.post(
                    '/auth/refresh',
                    {},
                    { baseURL: '/api/v1', withCredentials: true }
                );

                const newAccessToken = data.access_token;

                // 2. Elite fix: Update the default header for future requests
                api.defaults.headers.common['Authorization'] = `Bearer ${newAccessToken}`;

                // 3. Process queued requests with the new token
                processQueue(null, newAccessToken);

                // 4. Retry original request with new token
                originalRequest.headers['Authorization'] = `Bearer ${newAccessToken}`;
                return api(originalRequest);
            } catch (refreshError) {
                // If refresh fails, just return the rejected promise.
                // AuthContext will catch this and gracefully set user to null.
                processQueue(refreshError, null);
                return Promise.reject(refreshError);
            } finally {
                isRefreshing = false;
            }
        }
        return Promise.reject(error);
    }
);