import request from './request';
import type { Course, PageResponse, ApiResponse } from '@/types';

/** 获取课程列表 */
export const getCourses = (params: {
  keyword?: string;
  status?: string;
  category?: string;
  sortField?: string;
  sortOrder?: string;
  page?: number;
  pageSize?: number;
}): Promise<ApiResponse<PageResponse<Course>>> => {
  return request.get('/courses', { params });
};

/** 获取课程分类列表 */
export const getCourseCategories = (): Promise<ApiResponse<string[]>> => {
  return request.get('/courses/categories');
};

/** 创建课程 */
export const createCourse = (data: Omit<Course, 'id' | 'created_at' | 'student_count'>): Promise<ApiResponse<Course>> => {
  return request.post('/courses', data);
};

/** 更新课程 */
export const updateCourse = (id: number, data: Partial<Course>): Promise<ApiResponse<Course>> => {
  return request.put(`/courses/${id}`, data);
};

/** 删除课程 */
export const deleteCourse = (id: number): Promise<ApiResponse<null>> => {
  return request.delete(`/courses/${id}`);
};

/** 切换课程状态 */
export const toggleCourseStatus = (id: number): Promise<ApiResponse<Course>> => {
  return request.patch(`/courses/${id}/status`);
};