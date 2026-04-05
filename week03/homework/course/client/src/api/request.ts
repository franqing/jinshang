import axios, { InternalAxiosRequestConfig } from 'axios';
import { message } from 'antd';
import { getToken, clearToken } from '@/utils/token';

const request = axios.create({
  baseURL: '/api',
  timeout: 8000,
  headers: {
    'Content-Type': 'application/json;charset=utf-8',
  },
});

// 请求拦截器
request.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
    const token = getToken();
    if (token && config.headers) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

// 响应拦截器（这里是你报错的根源！）
request.interceptors.response.use(
  (response) => {
    const res = response.data;

    // ✅ 正确：后端成功是 code: 0
    if (res.code !== 0) {
      message.error(res.msg || '操作失败');
      return Promise.reject(res);
    }
    return res;
  },
  (error) => {
    if (error.response?.status === 401) {
      message.error('登录已过期，请重新登录');
      clearToken();
      window.location.href = '/login';
    } else {
      message.error('网络异常，请稍后重试');
    }
    return Promise.reject(error);
  }
);

export default request;