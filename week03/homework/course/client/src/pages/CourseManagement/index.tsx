import React, { useState, useEffect } from 'react';
import {
  Table,
  Button,
  Input,
  Select,
  Modal,
  Form,
  message,
  Space,
  Popconfirm,
  Tag,
  InputNumber,
  Typography,
} from 'antd';
import type { TableColumnsType } from 'antd';
import {
  PlusOutlined,
  EditOutlined,
  DeleteOutlined,
  SearchOutlined,
} from '@ant-design/icons';
import {
  getCourses,
  getCourseCategories,
  createCourse,
  updateCourse,
  deleteCourse,
  toggleCourseStatus,
} from '@/api/courses';
import type { Course, PageResponse } from '@/types';

const { Title } = Typography;
const { Option } = Select;

const CourseManagement: React.FC = () => {
  const [form] = Form.useForm();
  const [loading, setLoading] = useState(false);
  const [dataSource, setDataSource] = useState<Course[]>([]);
  const [total, setTotal] = useState(0);
  const [categories, setCategories] = useState<string[]>([]);
  const [modalVisible, setModalVisible] = useState(false);
  const [currentCourse, setCurrentCourse] = useState<Course | null>(null);
  
  // ✅ 关键修改1：新增unsorted状态，默认无排序
  const [searchParams, setSearchParams] = useState({
    keyword: '',
    status: '',
    category: '',
    sortField: '', // 默认空（无排序）
    sortOrder: '', // 默认空（无排序）
    page: 1,
    pageSize: 10,
  });

  useEffect(() => {
    const fetchCategories = async () => {
      try {
        const res = await getCourseCategories();
        setCategories(res.data);
      } catch (err) {
        console.error('获取课程分类失败:', err);
        message.error('获取课程分类失败，请刷新重试');
      }
    };
    fetchCategories();
  }, []);

  useEffect(() => {
    const fetchCourses = async () => {
      setLoading(true);
      try {
        // ✅ 直接传递参数（不再转换sortOrder）
        const params = { ...searchParams };
        const res = await getCourses(params);
        const data = res.data as PageResponse<Course>;
        setDataSource(data.list);
        setTotal(data.total);
      } catch (err) {
        console.error('获取课程列表失败:', err);
        message.error('获取课程列表失败，请刷新重试');
      } finally {
        setLoading(false);
      }
    };
    fetchCourses();
  }, [searchParams]);

  const handleSearch = () => {
    setSearchParams(prev => ({ ...prev, page: 1 }));
  };

  const handleReset = () => {
    // ✅ 关键修改2：重置时恢复无排序状态
    setSearchParams({
      keyword: '',
      status: '',
      category: '',
      sortField: '', // 清空排序字段
      sortOrder: '', // 清空排序方向
      page: 1,
      pageSize: 10,
    });
  };

  // ✅ 关键修改3：处理表格排序/取消排序逻辑
  const handleTableChange = (pagination: any, _filters: any, sorter: any) => {
    console.log('Table change event:', { pagination, sorter, currentSort: { field: searchParams.sortField, order: searchParams.sortOrder } });

    setSearchParams(prev => ({
      ...prev,
      page: pagination.current,
      pageSize: pagination.pageSize,
      // sorter.order为空 → 取消排序（清空参数）
      sortField: sorter.field || '',
      sortOrder: sorter.order || '',
    }));
  };

  const handleAdd = () => {
    setCurrentCourse(null);
    form.resetFields();
    setModalVisible(true);
  };

  const handleEdit = (record: Course) => {
    setCurrentCourse(record);
    form.setFieldsValue({
      name: record.name,
      description: record.description,
      instructor: record.instructor,
      category: record.category,
      status: record.status,
      lesson_count: record.lesson_count,
    });
    setModalVisible(true);
  };

  const handleDelete = async (id: number) => {
    try {
      await deleteCourse(id);
      message.success('课程删除成功');
      setSearchParams(prev => ({ ...prev, page: 1 }));
    } catch (err) {
      console.error('删除课程失败:', err);
      message.error('课程删除失败，请稍后重试');
    }
  };

  const handleToggleStatus = async (record: Course) => {
    try {
      await toggleCourseStatus(record.id);
      message.success(record.status === 'published' ? '课程已下架' : '课程已发布');
      setSearchParams(prev => ({ ...prev }));
    } catch (err) {
      console.error('切换课程状态失败:', err);
      message.error('操作失败，请稍后重试');
    }
  };

  const handleSubmit = async () => {
    try {
      const values = await form.validateFields();
      if (currentCourse) {
        await updateCourse(currentCourse.id, values);
        message.success('课程编辑成功');
      } else {
        await createCourse(values);
        message.success('课程新增成功');
      }
      setModalVisible(false);
      setSearchParams(prev => ({ ...prev, page: 1 }));
    } catch (err) {
      console.error('提交课程表单失败:', err);
      message.error('操作失败，请检查表单信息');
    }
  };

  const columns: TableColumnsType<Course> = [
    {
      title: '课程名称',
      dataIndex: 'name',
      key: 'name',
      ellipsis: true,
      render: (text: string, record: Course) => (
        <div>
          <div className="font-medium">{text}</div>
          <div className="text-gray-500 text-sm line-clamp-1">
            {record.description || '无描述'}
          </div>
        </div>
      ),
    },
    {
      title: '讲师',
      dataIndex: 'instructor',
      key: 'instructor',
    },
    {
      title: '分类',
      dataIndex: 'category',
      key: 'category',
      render: (category: string) => <Tag color="blue">{category}</Tag>,
    },
    {
      title: '课时',
      dataIndex: 'lesson_count',
      key: 'lesson_count',
    },
    {
      title: '选课人数',
      dataIndex: 'student_count',
      key: 'student_count',
      sorter: true, // 开启排序
      // ✅ 关键修改4：正确回显排序状态
      sortOrder: searchParams.sortField === 'student_count' && searchParams.sortOrder
        ? (searchParams.sortOrder === 'ascend' ? 'ascend' : 'descend')
        : undefined,
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      filters: [
        { text: '已发布', value: 'published' },
        { text: '草稿', value: 'draft' },
      ],
      render: (status: string) => (
        <Tag color={status === 'published' ? 'green' : 'gray'}>
          {status === 'published' ? '已发布' : '草稿'}
        </Tag>
      ),
    },
    {
      title: '操作',
      key: 'action',
      render: (_: any, record: Course) => (
        <Space size="small">
          <Button 
            type="text" 
            icon={<EditOutlined />} 
            onClick={() => handleEdit(record)}
            size="small"
          >
            编辑
          </Button>
          <Button 
            type="text" 
            onClick={() => handleToggleStatus(record)}
            className={record.status === 'published' ? 'text-orange-600' : 'text-green-600'}
            size="small"
          >
            {record.status === 'published' ? '下架' : '发布'}
          </Button>
          <Popconfirm
            title="确定要删除该课程吗？"
            onConfirm={() => handleDelete(record.id)}
            okText="确定"
            cancelText="取消"
            placement="left"
          >
            <Button type="text" danger icon={<DeleteOutlined />} size="small">
              删除
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  return (
    <div className="p-4">
      <div className="flex justify-between items-center mb-6">
        <Title level={2} className="m-0">课程管理</Title>
        <Button type="primary" icon={<PlusOutlined />} onClick={handleAdd}>
          新增课程
        </Button>
      </div>

      <div className="flex flex-wrap gap-4 mb-6 items-center">
        <Input
          placeholder="搜索课程名/讲师"
          value={searchParams.keyword}
          onChange={(e) => setSearchParams(prev => ({ ...prev, keyword: e.target.value }))}
          onPressEnter={handleSearch}
          style={{ width: 200 }}
          allowClear
        />
        <Select
          placeholder="全部状态"
          value={searchParams.status}
          onChange={(value) => setSearchParams(prev => ({ ...prev, status: value }))}
          style={{ width: 120 }}
          allowClear
        >
          <Option value="published">已发布</Option>
          <Option value="draft">草稿</Option>
        </Select>
        <Select
          placeholder="全部分类"
          value={searchParams.category}
          onChange={(value) => setSearchParams(prev => ({ ...prev, category: value }))}
          style={{ width: 120 }}
          allowClear
        >
          {categories.map(cat => (
            <Option key={cat} value={cat}>{cat}</Option>
          ))}
        </Select>
        <Button type="primary" icon={<SearchOutlined />} onClick={handleSearch}>
          搜索
        </Button>
        <Button onClick={handleReset}>重置</Button>
      </div>

      <Table
        columns={columns}
        dataSource={dataSource}
        rowKey="id"
        loading={loading}
        pagination={{
          current: searchParams.page,
          pageSize: searchParams.pageSize,
          total,
          showSizeChanger: true,
          showQuickJumper: true,
          showTotal: (total) => `共 ${total} 条记录`,
          pageSizeOptions: ['10', '20', '50'],
        }}
        onChange={handleTableChange}
        scroll={{ x: 'max-content' }}
      />

      <Modal
        title={currentCourse ? '编辑课程' : '新增课程'}
        open={modalVisible}
        onCancel={() => setModalVisible(false)}
        onOk={handleSubmit}
        destroyOnHidden
        maskClosable={false}
        width={600}
        okText="保存"
        cancelText="取消"
      >
        <Form
          form={form}
          layout="vertical"
          initialValues={{
            status: 'draft',
            lesson_count: 0,
          }}
        >
          <Form.Item
            name="name"
            label="课程名称"
            rules={[{ required: true, message: '请输入课程名称' }]}
          >
            <Input placeholder="请输入课程名称" />
          </Form.Item>
          
          <Form.Item
            name="description"
            label="课程描述"
          >
            <Input.TextArea placeholder="请输入课程描述" rows={3} />
          </Form.Item>
          
          <Form.Item
            name="instructor"
            label="讲师"
            rules={[{ required: true, message: '请输入讲师姓名' }]}
          >
            <Input placeholder="请输入讲师姓名" />
          </Form.Item>
          
          <Form.Item
            name="category"
            label="分类"
            rules={[{ required: true, message: '请选择课程分类' }]}
          >
            <Select placeholder="请选择课程分类">
              {categories.map(cat => (
                <Option key={cat} value={cat}>{cat}</Option>
              ))}
            </Select>
          </Form.Item>
          
          <div className="grid grid-cols-2 gap-4">
            <Form.Item
              name="lesson_count"
              label="课时数"
              rules={[
                { required: true, message: '请输入课时数' },
                { type: 'number', min: 0, message: '课时数不能为负数' }
              ]}
            >
              <InputNumber min={0} style={{ width: '100%' }} />
            </Form.Item>
            
            <Form.Item
              name="status"
              label="状态"
            >
              <Select>
                <Option value="draft">草稿</Option>
                <Option value="published">已发布</Option>
              </Select>
            </Form.Item>
          </div>
        </Form>
      </Modal>
    </div>
  );
};

export default CourseManagement;