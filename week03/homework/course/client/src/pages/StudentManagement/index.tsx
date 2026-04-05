import { useState, useEffect } from 'react';
import {
  Table, Button, Input, Select, Modal, Form, message,
  Space, Popconfirm, Tag, Typography
} from 'antd';
import {
  PlusOutlined, EditOutlined, DeleteOutlined, SearchOutlined
} from '@ant-design/icons';

import {
  getStudents,
  getStudentClasses,
  createStudent,
  updateStudent,
  deleteStudent
} from '@/api/students';
import { getCourses } from '@/api/courses';
import type { Course } from '@/types';

const { Title } = Typography;
const { Option } = Select;

const StudentManagement = () => {
  const [form] = Form.useForm();
  const [loading, setLoading] = useState(false);
  const [dataSource, setDataSource] = useState<any[]>([]);
  const [total, setTotal] = useState(0);
  const [classOptions, setClassOptions] = useState<string[]>([]);
  const [courseOptions, setCourseOptions] = useState<Course[]>([]);
  const [modalVisible, setModalVisible] = useState(false);
  const [currentStudent, setCurrentStudent] = useState<any>(null);

  const [searchParams, setSearchParams] = useState({
    keyword: '',
    className: '',
    page: 1,
    pageSize: 10,
  });

  // 获取班级和课程
  useEffect(() => {
    const fetchOptions = async () => {
      try {
        const [classRes, courseRes] = await Promise.all([
          getStudentClasses(),
          getCourses({ pageSize: 1000 })
        ]);
        const classData = Array.isArray(classRes.data) ? classRes.data : [];
        const courseList = courseRes.data?.list || [];
        setClassOptions(classData);
        setCourseOptions(Array.isArray(courseList) ? courseList : []);
      } catch (err) {
        console.error('获取班级/课程失败:', err);
      }
    };
    fetchOptions();
  }, []);

  // 获取学生列表
  useEffect(() => {
    const fetchStudents = async () => {
      setLoading(true);
      try {
        const res = await getStudents(searchParams);
        const studentList = Array.isArray(res.data?.list) ? res.data.list : [];
        setDataSource(studentList);
        setTotal(res.data?.total || 0);
      } catch (err) {
        console.error('获取学生失败', err);
        message.error('获取学生列表失败');
        setDataSource([]);
        setTotal(0);
      } finally {
        setLoading(false);
      }
    };
    fetchStudents();
  }, [searchParams]);

  const handleSearch = () => {
    setSearchParams(prev => ({ ...prev, page: 1 }));
  };

  const handleReset = () => {
    setSearchParams({
      keyword: '',
      className: '',
      page: 1,
      pageSize: 10
    });
  };

  const handleAdd = () => {
    setCurrentStudent(null);
    form.resetFields();
    setModalVisible(true);
  };

  const handleEdit = (record: any) => {
    setCurrentStudent(record);
    form.setFieldsValue({
      ...record,
      course_ids: record.course_ids || []
    });
    setModalVisible(true);
  };

  const handleDelete = async (id: number) => {
    try {
      await deleteStudent(id);
      message.success('删除成功');
      handleSearch();
    } catch (err) {
      console.error('删除失败:', err);
      message.error('删除失败');
    }
  };

  const handleSubmit = async () => {
    try {
      const values = await form.validateFields();

      if (currentStudent) {
        await updateStudent(currentStudent.id, values);
        message.success('修改成功');
      } else {
        await createStudent(values);
        message.success('新增成功');
      }
      setModalVisible(false);
      handleSearch();
    } catch (err) {
      console.error('提交失败:', err);
    }
  };

  const columns = [
    { title: '姓名', dataIndex: 'name', width: 100 },
    { title: '学号', dataIndex: 'student_no', width: 100 },
    { 
      title: '班级', 
      dataIndex: 'class_name', 
      width: 100,
      render: (c: string) => <Tag>{c}</Tag> 
    },
    {
      title: '联系方式',
      width: 140,
      render: (_: any, r: any) => (
        <div style={{ fontSize: 12 }}>
          <div>{r.phone || '-'}</div>
          <div style={{ color: '#999' }}>{r.email || '-'}</div>
        </div>
      )
    },
    {
      title: '已选课程',
      dataIndex: 'course_ids',
      width: 200,
      render: (courseIds: number[]) => {
        const ids = Array.isArray(courseIds) ? courseIds : [];
        const courses = courseOptions.filter((c: Course) => ids.includes(c.id));
        return courses.length > 0 ? (
          <div>
            {courses.map((c: Course) => (
              <Tag key={c.id} color="blue">{c.name}</Tag>
            ))}
          </div>
        ) : '-';
      }
    },
    {
      title: '状态',
      dataIndex: 'status',
      width: 80,
      render: (s: string) => (
        <Tag color={s === 'active' ? 'green' : 'red'}>
          {s === 'active' ? '正常' : '禁用'}
        </Tag>
      )
    },
    {
      title: '操作',
      width: 150,
      render: (_: any, r: any) => (
        <Space>
          <Button 
            type="link" 
            size="small"
            icon={<EditOutlined />} 
            onClick={() => handleEdit(r)}
          >
            编辑
          </Button>
          <Popconfirm 
            title="确定删除该学生吗？" 
            onConfirm={() => handleDelete(r.id)}
          >
            <Button 
              type="link"
              danger 
              size="small"
              icon={<DeleteOutlined />}
            >
              删除
            </Button>
          </Popconfirm>
        </Space>
      )
    }
  ];

  return (
    <div style={{ padding: 20 }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 16, alignItems: 'center' }}>
        <Title level={2} style={{ margin: 0 }}>学生管理</Title>
        <Button type="primary" icon={<PlusOutlined />} onClick={handleAdd}>
          新增学生
        </Button>
      </div>

      <div style={{ display: 'flex', gap: 8, marginBottom: 16, flexWrap: 'wrap', alignItems: 'center' }}>
        <Input
          placeholder="搜索姓名/学号"
          value={searchParams.keyword}
          onChange={e => setSearchParams({ ...searchParams, keyword: e.target.value })}
          style={{ width: 200 }}
          allowClear
        />

        <Select
          placeholder="全部班级"
          allowClear
          value={searchParams.className || undefined}
          onChange={v => setSearchParams({ ...searchParams, className: v || '' })}
          style={{ width: 150 }}
        >
          {classOptions.map(c => (
            <Option key={c} value={c}>{c}</Option>
          ))}
        </Select>

        <Button type="primary" icon={<SearchOutlined />} onClick={handleSearch}>
          搜索
        </Button>
        <Button onClick={handleReset}>重置</Button>
      </div>

      <Table
        rowKey="id"
        loading={loading}
        columns={columns}
        dataSource={dataSource}
        pagination={{
          current: searchParams.page,
          pageSize: searchParams.pageSize,
          total,
          showSizeChanger: true,
          pageSizeOptions: ['10', '20', '50', '100'],
          onChange: page => setSearchParams(prev => ({ ...prev, page })),
          onShowSizeChange: (_, pageSize) =>
            setSearchParams(prev => ({ ...prev, pageSize, page: 1 }))
        }}
        scroll={{ x: 1200 }}
      />

      <Modal
        title={currentStudent ? '编辑学生' : '新增学生'}
        open={modalVisible}
        onCancel={() => setModalVisible(false)}
        onOk={handleSubmit}
        width={600}
      >
        <Form form={form} layout="vertical">
          <Form.Item 
            name="name" 
            label="姓名" 
            rules={[{ required: true, message: '请输入姓名' }]}
          >
            <Input placeholder="请输入学生姓名" />
          </Form.Item>

          <Form.Item 
            name="student_no" 
            label="学号" 
            rules={[{ required: true, message: '请输入学号' }]}
          >
            <Input placeholder="请输入学号" />
          </Form.Item>

          <Form.Item name="class_name" label="班级">
            <Select placeholder="请选择班级" allowClear>
              {classOptions.map(c => (
                <Option key={c} value={c}>{c}</Option>
              ))}
            </Select>
          </Form.Item>

          <Form.Item name="phone" label="手机号">
            <Input placeholder="请输入手机号" />
          </Form.Item>

          <Form.Item name="email" label="邮箱">
            <Input type="email" placeholder="请输入邮箱" />
          </Form.Item>

          <Form.Item name="course_ids" label="选择课程">
            <Select
              mode="multiple"
              placeholder="请选择学生选修的课程"
              allowClear
            >
              {courseOptions.map(c => (
                <Option key={c.id} value={c.id}>
                  {c.name}
                </Option>
              ))}
            </Select>
          </Form.Item>

          <Form.Item 
            name="status" 
            label="状态"
            initialValue="active"
          >
            <Select>
              <Option value="active">正常</Option>
              <Option value="inactive">禁用</Option>
            </Select>
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
};

export default StudentManagement;