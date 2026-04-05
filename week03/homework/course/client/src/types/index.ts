// 通用响应类型
export interface ApiResponse<T = any> {
    code: number;
    msg: string;
    data: T;
  }
  
  // 登录相关类型
  export interface LoginParams {
    username: string;
    password: string;
  }
  
  export interface UserInfo {
    id: number;
    username: string;
    name: string;
    role: string;
  }
  
  export interface LoginResponse {
    token: string;
    user: UserInfo;
  }
  
  // 分页响应类型
  export interface PageResponse<T> {
    list: T[];
    total: number;
    page: number;
    pageSize: number;
  }
  
  // 课程类型
  export interface Course {
    id: number;
    name: string;
    description: string;
    instructor: string;
    category: string;
    status: 'published' | 'draft';
    lesson_count: number;
    student_count: number;
    created_at: string;
  }
  
  // 学生类型
  export interface Student {
    id: number;
    name: string;
    student_no: string;
    class_name: string;
    phone: string;
    email: string;
    status: 'active' | 'inactive';
    course_ids: number[];
    enrolledCourses?: { id: number; name: string }[];
  }
  
  // 工作台数据类型
  export interface DashboardStats {
    totalCourses: number;
    publishedCourses: number;
    totalStudents: number;
    activeStudents: number;
  }
  
  export interface EnrollmentItem {
    name: string;
    value: number;
  }
  
  export interface ActivityItem {
    date: string;
    label: string;
    students: number;
    duration: number;
  }
  
  export interface DistributionItem {
    name: string;
    value: number;
  }
  
  export interface DashboardData {
    stats: DashboardStats;
    charts: {
      enrollment: EnrollmentItem[];
      activity: ActivityItem[];
      statusDist: DistributionItem[];
      categoryDist: DistributionItem[];
    };
  }