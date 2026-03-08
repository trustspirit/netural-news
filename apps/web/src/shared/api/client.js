import axios from 'axios';

const apiClient = axios.create({
  baseURL: '/api',
  headers: {
    'Content-Type': 'application/json',
  },
  timeout: 30000,
});

let loadingCount = 0;

apiClient.interceptors.request.use(
  (config) => {
    loadingCount += 1;
    return config;
  },
  (error) => {
    loadingCount = Math.max(0, loadingCount - 1);
    return Promise.reject(error);
  }
);

apiClient.interceptors.response.use(
  (response) => {
    loadingCount = Math.max(0, loadingCount - 1);
    return response;
  },
  (error) => {
    loadingCount = Math.max(0, loadingCount - 1);

    if (error.response) {
      const { status, data } = error.response;
      const message = data?.message || data?.error || error.message;

      if (status === 401) {
        // Unauthorized - could redirect to login
        console.warn('Unauthorized request:', message);
      } else if (status === 404) {
        console.warn('Resource not found:', message);
      } else if (status >= 500) {
        console.error('Server error:', message);
      }
    } else if (error.request) {
      console.error('Network error: No response received');
    } else {
      console.error('Request error:', error.message);
    }

    return Promise.reject(error);
  }
);

export function getLoadingCount() {
  return loadingCount;
}

export function isLoading() {
  return loadingCount > 0;
}

export { apiClient };
export default apiClient;
