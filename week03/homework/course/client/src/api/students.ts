import request from '@/utils/request';

// 获取学生列表
export const getStudents = (params: any) => {
  return request.get('/students', { params });
};

// 获取班级列表
export const getStudentClasses = () => {
  return request.get('/students/classes');
};

// 新增学生
export const createStudent = (data: any) => {
  return request.post('/students', data);
};

// 修改学生
export const updateStudent = (id: number, data: any) => {
  return request.put(`/students/${id}`, data);
};

// 删除学生
export const deleteStudent = (id: number) => {
  return request.delete(`/students/${id}`);
};