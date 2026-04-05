import request from './request';
import type { LoginParams, LoginResponse, UserInfo, ApiResponse } from '@/types';

/** 登录接口 */
export const login = (params: LoginParams): Promise<ApiResponse<LoginResponse>> => {
  return request.post('/auth/login', params);
};

/** 获取当前用户信息 */
export const getCurrentUser = (): Promise<ApiResponse<UserInfo>> => {
  return request.get('/auth/me');
};