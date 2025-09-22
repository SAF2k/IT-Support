import axios, { AxiosInstance } from 'axios';
import Cookies from 'js-cookie';

const API_BASE_URL = process.env.NEXT_PUBLIC_API_BASE_URL || 'http://192.168.2.106';
const AUTH_PORT = process.env.NEXT_PUBLIC_AUTH_SERVICE_PORT || '8001';
const ASSET_PORT = process.env.NEXT_PUBLIC_ASSET_SERVICE_PORT || '8002';
const FORM_PORT = process.env.NEXT_PUBLIC_FORM_SERVICE_PORT || '8003';

// Create separate axios instances for each service
export const authAPI = axios.create({
  baseURL: process.env.NEXT_PUBLIC_AUTH_API_URL,
  withCredentials: true,
});


export const assetAPI = axios.create({ baseURL: '/api/assets', withCredentials: true });
export const formAPI  = axios.create({ baseURL: '/api',         withCredentials: true });


// export const assetAPI = axios.create({
//   baseURL: process.env.NEXT_PUBLIC_ASSET_API_URL || 'http://192.168.2.106:8003/api/v1',
//   withCredentials: true,
// });

// export const formAPI = axios.create({
//   baseURL: process.env.NEXT_PUBLIC_FORM_API_URL || 'http://192.168.2.106:8003/api/v1',
//   withCredentials: true,
// });

// Add JWT token to protected requests - fix parameter type
const addAuthInterceptor = (apiInstance: AxiosInstance) => {
  apiInstance.interceptors.request.use((config) => {
    if (typeof window !== 'undefined') {
      const token = Cookies.get('authToken');
      if (token) {
        config.headers.Authorization = `Bearer ${token}`;
      }
    }
    return config;
  });
};

// Apply interceptors to protected services
addAuthInterceptor(assetAPI);
addAuthInterceptor(formAPI);
