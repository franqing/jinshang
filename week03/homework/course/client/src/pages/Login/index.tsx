import React, { useState } from 'react';
import { Form, Input, Button, Card, Layout, Typography, Avatar, message } from 'antd';
import { UserOutlined, LockOutlined } from '@ant-design/icons';
import { useNavigate } from 'react-router-dom';
import { login } from '@/api/auth';
import { setToken } from '@/utils/token';
import type { LoginParams } from '@/types';

const { Content } = Layout;
const { Title } = Typography;

const Login: React.FC = () => {
  const [loading, setLoading] = useState(false);
  const navigate = useNavigate();

  // 提交登录
  const handleSubmit = async (values: { username: string; password: string }) => {
    if (!values.username || !values.password) {
      message.warning('请输入账号和密码！');
      return;
    }
  
    setLoading(true);
    try {
      const response = await login(values as LoginParams);
  
      // 检查响应状态码
      if (response.code === 0 && response.data?.token) { 
        setToken(response.data.token); // 保存 token
        message.success('登录成功！');
        navigate('/dashboard');
      } else {
        message.error(`登录失败：${response.msg || '账号或密码错误'}`);
      }
    } catch (error: any) {
      console.error('登录请求失败详情:', error);
      if (error.response) {
        message.error(`登录失败：${error.response.data.msg || '服务器错误'}`);
      } else if (error.request) {
        message.error('登录失败：无法连接到服务器，请检查后端服务是否启动');
      } else {
        message.error(`登录失败：${error.message}`);
      }
    } finally {
      setLoading(false);
    }
  };
  return (
    <Layout className="h-screen bg-gray-50 flex items-center justify-center">
      <Content>
        <Card className="w-[420px] shadow-lg rounded-xl border border-gray-100">
          <div className="text-center mb-8">
            <Avatar size={72} icon={<UserOutlined />} className="mb-4" />
            <Title level={2} className="m-0">在线学习管理平台</Title>
          </div>
          
          <Form
            name="login_form"
            initialValues={{ username: 'admin', password: 'admin123' }}
            onFinish={handleSubmit}
            layout="vertical"
            size="large"
          >
            <Form.Item
              name="username"
              label="用户名"
              rules={[{ required: true, message: '请输入用户名' }]}
            >
              <Input prefix={<UserOutlined className="text-gray-400" />} placeholder="请输入用户名" />
            </Form.Item>
            
            <Form.Item
              name="password"
              label="密码"
              rules={[{ required: true, message: '请输入密码' }]}
            >
              <Input.Password prefix={<LockOutlined className="text-gray-400" />} placeholder="请输入密码" />
            </Form.Item>
            
            <div className="text-gray-500 text-sm mb-6">测试账号：admin / admin123</div>
            
            <Form.Item>
              <Button type="primary" htmlType="submit" loading={loading} block>
                登录
              </Button>
            </Form.Item>
          </Form>
        </Card>
      </Content>
    </Layout>
  );
};

export default Login;