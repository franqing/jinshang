import React from 'react';
import { createBrowserRouter, RouterProvider, Navigate } from 'react-router-dom';
import { getToken } from '@/utils/token';
import Login from '@/pages/Login';
import Dashboard from '@/pages/Dashboard';
import CourseManagement from '@/pages/CourseManagement';
import StudentManagement from '@/pages/StudentManagement';
import LearningSummary from '@/pages/LearningSummary';
import AppLayout from '@/components/Layout';

// 登录验证路由
const PrivateRoute = ({ children }: { children: React.ReactNode }) => {
  const token = getToken();
  if (!token) {
    return <Navigate to="/login" replace />;
  }
  return <>{children}</>;
};

// 路由配置
const router = createBrowserRouter([
  {
    path: '/login',
    element: <Login />,
  },
  {
    path: '/',
    element: (
      <PrivateRoute>
        <AppLayout />
      </PrivateRoute>
    ),
    children: [
      { path: '/', element: <Navigate to="/dashboard" replace /> },
      { path: '/dashboard', element: <Dashboard /> },
      { path: '/courses', element: <CourseManagement /> },
      { path: '/students', element: <StudentManagement /> },
      { path: '/summary', element: <LearningSummary /> },
    ],
  },
  {
    path: '*',
    element: <Navigate to="/dashboard" replace />,
  },
]);

const AppRouter: React.FC = () => {
  return <RouterProvider router={router} />;
};

export default AppRouter;