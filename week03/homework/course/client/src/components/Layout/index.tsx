import React, { useState, useEffect } from 'react';
import { Layout, Menu, Avatar, Dropdown, Space, message } from 'antd';
import {
  DashboardOutlined,
  BookOutlined,
  UserOutlined,
  FileTextOutlined,
  LogoutOutlined,
} from '@ant-design/icons';
import { Outlet, useNavigate } from 'react-router-dom';
import { clearToken } from '@/utils/token';
import { getCurrentUser } from '@/api/auth';
import type { UserInfo } from '@/types';

const { Header, Sider, Content } = Layout;

const AppLayout: React.FC = () => {
  const [collapsed, setCollapsed] = useState(false);
  const [currentUser, setCurrentUser] = useState<UserInfo | null>(null);
  const navigate = useNavigate();

  // 获取用户信息
  useEffect(() => {
    const fetchUserInfo = async () => {
      try {
        const res = await getCurrentUser();
        setCurrentUser(res.data);
      } catch (err) {
        console.error('获取用户信息失败:', err);
      }
    };
    fetchUserInfo();
  }, []);

  // 退出登录
  const handleLogout = () => {
    clearToken();
    navigate('/login');
    message.success('退出登录成功');
  };

  // 菜单配置
  const menuItems = [
    {
      key: '/dashboard',
      icon: <DashboardOutlined />,
      label: '工作台',
    },
    {
      key: '/courses',
      icon: <BookOutlined />,
      label: '课程管理',
    },
    {
      key: '/students',
      icon: <UserOutlined />,
      label: '学生管理',
    },
    {
      key: '/summary',
      icon: <FileTextOutlined />,
      label: '学习总结',
    },
  ];

  // 用户下拉菜单
  const userMenuItems = [
    {
      key: 'logout',
      icon: <LogoutOutlined />,
      label: '退出登录',
      onClick: handleLogout,
    },
  ];

  // 菜单点击事件
  const handleMenuClick = (e: { key: string }) => {
    navigate(e.key);
  };

  return (
    <Layout style={{ minHeight: '100vh' }}>
      {/* 核心修改：给侧边栏设置固定定位 + 占满视口高度 */}
      <Sider
        collapsible
        collapsed={collapsed}
        onCollapse={setCollapsed}
        style={{
          position: 'fixed', // 固定定位，下滑不跟随
          top: 0,            // 顶部对齐
          left: 0,           // 左侧对齐
          height: '100vh',   // 高度占满视口
          zIndex: 1,         // 保证不被内容覆盖
        }}
      >
        <div className="py-4 px-2 text-center font-bold text-lg text-white">学习管理平台</div>
        <Menu
          theme="dark"
          mode="inline"
          items={menuItems}
          onClick={handleMenuClick}
          selectedKeys={[window.location.pathname]}
          style={{ height: '100%' }} // 菜单占满侧边栏高度
        />
      </Sider>
      {/* 右侧内容区：给左侧留出侧边栏宽度，避免被遮挡 */}
      <Layout style={{ marginLeft: collapsed ? '80px' : '200px' }}>
        <Header className="flex items-center justify-end px-4 bg-white shadow-sm">
          <Dropdown menu={{ items: userMenuItems }} placement="bottomRight">
            <Space className="cursor-pointer">
              <Avatar icon={<UserOutlined />} />
              <span className="font-medium">{currentUser?.name || '管理员'}</span>
            </Space>
          </Dropdown>
        </Header>
        <Content className="m-4 p-6 bg-white rounded-lg shadow-sm">
          <Outlet />
        </Content>
      </Layout>
    </Layout>
  );
};

export default AppLayout;