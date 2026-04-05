import request from './request';
import type { ApiResponse } from '@/types';

/** 获取学习总结 */
export const getSummary = (): Promise<ApiResponse<{ content: string }>> => {
  return request.get('/summary');
};