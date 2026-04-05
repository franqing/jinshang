import axios from 'axios';
import { getToken } from './token';

const request = axios.create({
  baseURL: '/api'
});

// ✅ 请求拦截器：自动附加认证 token
request.interceptors.request.use(config => {
  const token = getToken();
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

// ✅ 响应拦截器：自动unwrap API响应格式
request.interceptors.response.use(
  response => {
    // 后端返回格式: { code: 0, msg: 'success', data: {...} }
    // axios 会包装它为: { data: { code: 0, msg: 'success', data: {...} }, ... }
    // 我们这里直接返回 response.data，让调用方可以直接访问 res.code/msg/data
    return response.data;
  },
  error => {
    // 错误时保持原样抛出
    return Promise.reject(error);
  }
);

export default request;