import React, { useState, useEffect } from 'react';
import { Table, Button, Input, Space, message } from 'antd';
import { DeleteOutlined, SearchOutlined } from '@ant-design/icons';
import { getUserList, deleteUser, UserItem } from '@/api/user'; // 引入真实接口

const UserList: React.FC = () => {
  // 1. 状态定义（与原mock版本一致，仅修改数据来源）
  const [loading, setLoading] = useState<boolean>(false);
  const [userList, setUserList] = useState<UserItem[]>([]);
  const [total, setTotal] = useState<number>(0);
  const [pageNum, setPageNum] = useState<number>(1);
  const [pageSize, setPageSize] = useState<number>(10);
  const [keyword, setKeyword] = useState<string>('');

  // 2. 获取数据：替换原mock调用为真实接口
  const fetchUserList = async () => {
    setLoading(true);
    try {
      // 调用真实后端接口
      const res = await getUserList({ pageNum, pageSize, keyword });
      if (res.code === 200) { // 后端成功码（根据实际调整）
        setUserList(res.data.list);
        setTotal(res.data.total);
      } else {
        message.error(res.msg || '获取用户列表失败');
      }
    } catch (error) {
      message.error('网络异常，获取用户列表失败');
    } finally {
      setLoading(false);
    }
  };

  // 3. 初始化/刷新数据
  useEffect(() => {
    fetchUserList();
  }, [pageNum, pageSize, keyword]);

  // 4. 删除用户：调用真实删除接口
  const handleDelete = async (id: number) => {
    try {
      const res = await deleteUser(id);
      if (res.code === 200) {
        message.success('删除成功');
        fetchUserList(); // 刷新列表
      } else {
        message.error(res.msg || '删除失败');
      }
    } catch (error) {
      message.error('网络异常，删除失败');
    }
  };

  // 5. 表格列定义（与原mock版本一致）
  const columns = [
    {
      title: 'ID',
      dataIndex: 'id',
      key: 'id',
    },
    {
      title: '姓名',
      dataIndex: 'name',
      key: 'name',
    },
    {
      title: '手机号',
      dataIndex: 'phone',
      key: 'phone',
    },
    {
      title: '邮箱',
      dataIndex: 'email',
      key: 'email',
    },
    {
      title: '创建时间',
      dataIndex: 'createTime',
      key: 'createTime',
    },
    {
      title: '操作',
      key: 'action',
      render: (_: any, record: UserItem) => (
        <Space size="middle">
          <Button
            type="primary"
            danger
            icon={<DeleteOutlined />}
            onClick={() => handleDelete(record.id)}
          >
            删除
          </Button>
        </Space>
      ),
    },
  ];

  // 6. 分页/搜索回调（与原mock版本一致）
  const handleTableChange = (pagination: any) => {
    setPageNum(pagination.current);
    setPageSize(pagination.pageSize);
  };

  const handleSearch = () => {
    setPageNum(1); // 搜索重置页码
    fetchUserList();
  };

  return (
    <div className="p-4">
      {/* 搜索栏 */}
      <div className="mb-4 flex items-center">
        <Input
          placeholder="请输入用户名搜索"
          value={keyword}
          onChange={(e) => setKeyword(e.target.value)}
          style={{ width: 300 }}
          onPressEnter={handleSearch}
        />
        <Button
          type="primary"
          icon={<SearchOutlined />}
          onClick={handleSearch}
          className="ml-2"
        >
          搜索
        </Button>
      </div>

      {/* 表格 */}
      <Table
        columns={columns}
        dataSource={userList}
        rowKey="id"
        loading={loading}
        pagination={{
          current: pageNum,
          pageSize: pageSize,
          total: total,
          showSizeChanger: true,
          showQuickJumper: true,
        }}
        onChange={handleTableChange}
      />
    </div>
  );
};

export default UserList;