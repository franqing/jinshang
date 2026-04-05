import request from './request';
import type { DashboardData, ApiResponse } from '@/types';

/** 获取工作台数据 */
export const getDashboardData = (): Promise<ApiResponse<DashboardData>> => {
  return request.get('/dashboard');
};