
import axios from 'axios';
import { GO_SERVER } from './config';
const instance = axios.create({
  baseURL: GO_SERVER, 
  withCredentials: true, // Ensure cookies are sent with requests
});

export default instance;
