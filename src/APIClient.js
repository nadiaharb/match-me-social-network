import axios from 'axios';
import { GO_SERVER } from './config';
// Create an Axios instance
const apiClient = axios.create({
    baseURL: GO_SERVER + '/api', // Adjust base URL as needed
    headers: {
        'Content-Type': 'application/json',
    },
});

// Add a request interceptor to include the JWT token
apiClient.interceptors.request.use(
    (config) => {
        const token = localStorage.getItem('token');
        if (token) {
            config.headers['Authorization'] = `Bearer ${token}`;
        }
        return config;
    },
    (error) => {
        console.log("Failed to include JWT")
        return Promise.reject(error);
    }
);

export default apiClient;