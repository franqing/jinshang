// 引入axios（需先安装：npm install axios）
import axios from 'axios';

// 1. 定义接口请求的基础配置（可抽离到src/utils/request.ts）
const request = axios.create({
  baseURL: (import.meta.env.VITE_API_BASE_URL as string) || '/api', // 后端接口基础地址（在.env文件配置）
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json',
  },
});

// 2. 请求拦截器（可选，比如加token）
request.interceptors.request.use(
  (config) => {
    // 从本地存储获取token，添加到请求头（根据后端要求调整）
    const token = localStorage.getItem('token');
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => Promise.reject(error)
);

// 3. 响应拦截器（统一处理错误）
request.interceptors.response.use(
  (response) => response.data, // 直接返回接口data层
  (error) => {
    console.error('接口请求失败：', error.message);
    // 可结合Ant Design的Message组件提示错误
    return Promise.reject(error);
  }
);

// 4. 定义TypeScript类型（与后端接口返回结构一致）
export interface UserItem {
  id: number;
  name: string;
  phone: string;
  email: string;
  createTime: string;
}

export interface UserListResponse {
  code: number;
  data: {
    list: UserItem[];
    total: number;
  };
  msg: string;
}

// 5. 封装真实接口（替换原mock函数）
/**
 * 获取用户列表
 * @param params - 分页/筛选参数
 */
export const getUserList = async (params: {
  pageNum: number;
  pageSize: number;
  keyword?: string;
}): Promise<UserListResponse> => {
  // 替换为真实后端接口路径（比如/api/user/list）
  return request.get('/api/user/list', { params });
};

/**
 * 删除用户
 * @param id - 用户ID
 */
export const deleteUser = async (id: number): Promise<{ code: number; msg: string }> => {
  return request.delete(`/api/user/${id}`);
};