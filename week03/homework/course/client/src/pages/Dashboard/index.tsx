import React, { useEffect, useRef, useState } from 'react';
import { Card, Row, Col, Spin } from 'antd';
import * as echarts from 'echarts';
import { getDashboardData } from '@/api/dashboard';
import type { DashboardData } from '@/types';

const Dashboard: React.FC = () => {
  // 四个图表的引用
  const chartRef1 = useRef<HTMLDivElement>(null); // 课程选课人数TOP8（柱状图）
  const chartRef2 = useRef<HTMLDivElement>(null); // 近7天学习活跃度（折线图）
  const chartRef3 = useRef<HTMLDivElement>(null); // 学生状态分布（饼图）
  const chartRef4 = useRef<HTMLDivElement>(null); // 课程分类分布（饼图）

  const [dashboardData, setDashboardData] = useState<DashboardData | null>(null);
  const [loading, setLoading] = useState(true);

  // 获取仪表盘数据
  useEffect(() => {
    const fetchDashboardData = async () => {
      try {
        const res = await getDashboardData();
        setDashboardData(res.data);
      } catch (err) {
        console.error('获取仪表盘数据失败:', err);
      } finally {
        setLoading(false);
      }
    };
    fetchDashboardData();
  }, []);

  // 初始化图表
  useEffect(() => {
    if (!dashboardData) return;

    // 初始化图表1：课程选课人数TOP8（柱状图）
    if (chartRef1.current) {
      const chart1 = echarts.init(chartRef1.current);
      const enrollmentData = dashboardData.charts.enrollment;
      chart1.setOption({
        grid: { top: 10, left: 10, right: 10, bottom: 10 },
        xAxis: {
          type: 'category',
          data: enrollmentData.map(item => item.name),
          axisLabel: { show: false },
          axisLine: { show: false },
          axisTick: { show: false },
        },
        yAxis: {
          type: 'value',
          axisLabel: { show: false },
          axisLine: { show: false },
          axisTick: { show: false },
          splitLine: { show: false },
        },
        series: [
          {
            data: enrollmentData.map(item => item.value),
            type: 'bar',
            itemStyle: { color: '#4096ff' },
            barWidth: '60%',
          },
        ],
        tooltip: { trigger: 'axis' },
      });
    }

    // 初始化图表2：近7天学习活跃度（折线图）
    if (chartRef2.current) {
      const chart2 = echarts.init(chartRef2.current);
      const activityData = dashboardData.charts.activity;
      chart2.setOption({
        grid: { top: 10, left: 10, right: 10, bottom: 10 },
        xAxis: {
          type: 'category',
          data: activityData.map(item => item.label),
          axisLabel: { show: false },
          axisLine: { show: false },
          axisTick: { show: false },
        },
        yAxis: {
          type: 'value',
          axisLabel: { show: false },
          axisLine: { show: false },
          axisTick: { show: false },
          splitLine: { show: false },
        },
        series: [
          {
            data: activityData.map(item => item.students),
            type: 'line',
            itemStyle: { color: '#4096ff' },
            lineWidth: 2,
            smooth: true,
            name: '学习人数',
          },
          {
            data: activityData.map(item => item.duration),
            type: 'line',
            itemStyle: { color: '#52c41a' },
            lineWidth: 2,
            smooth: true,
            name: '学习时长（小时)',
          },
        ],
        tooltip: { trigger: 'axis' },
      });
    }

    // 初始化图表3：学生状态分布（饼图）
    if (chartRef3.current) {
      const chart3 = echarts.init(chartRef3.current);
      chart3.setOption({
        tooltip: { trigger: 'item' },
        series: [
          {
            type: 'pie',
            radius: ['40%', '70%'],
            center: ['50%', '50%'],
            data: dashboardData.charts.statusDist,
            itemStyle: {
              color: function (params: any) {
                const colorList = ['#4096ff', '#fa8c16'];
                return colorList[params.dataIndex];
              },
            },
            label: { show: false },
            labelLine: { show: false },
          },
        ],
      });
    }

    // 初始化图表4：课程分类分布（饼图）
    if (chartRef4.current) {
      const chart4 = echarts.init(chartRef4.current);
      chart4.setOption({
        tooltip: { trigger: 'item' },
        series: [
          {
            type: 'pie',
            radius: ['40%', '70%'],
            center: ['50%', '50%'],
            data: dashboardData.charts.categoryDist,
            itemStyle: {
              color: function (params: any) {
                const colorList = ['#4096ff', '#722ed1', '#fa8c16', '#13c2c2'];
                return colorList[params.dataIndex % colorList.length];
              },
            },
            label: { show: false },
            labelLine: { show: false },
          },
        ],
      });
    }

    // 自适应窗口大小
    const resizeHandler = () => {
      chartRef1.current && echarts.init(chartRef1.current).resize();
      chartRef2.current && echarts.init(chartRef2.current).resize();
      chartRef3.current && echarts.init(chartRef3.current).resize();
      chartRef4.current && echarts.init(chartRef4.current).resize();
    };
    window.addEventListener('resize', resizeHandler);

    // 组件卸载时销毁图表
    return () => {
      window.removeEventListener('resize', resizeHandler);
      chartRef1.current && echarts.init(chartRef1.current).dispose();
      chartRef2.current && echarts.init(chartRef2.current).dispose();
      chartRef3.current && echarts.init(chartRef3.current).dispose();
      chartRef4.current && echarts.init(chartRef4.current).dispose();
    };
  }, [dashboardData]);

  return (
    <Spin spinning={loading} tip="加载数据中...">
      <div style={{ padding: '20px', background: '#f5f5f5', minHeight: '100vh' }}>
        {/* 顶部统计卡片：4个一行，和参考图完全一致 */}
        <Row gutter={[16, 16]} style={{ marginBottom: '16px' }}>
          <Col span={6}>
            <Card
              style={{
                borderRadius: '8px',
                boxShadow: '0 1px 2px rgba(0,0,0,0.1)',
                border: '1px solid #e8e8e8',
              }}
            >
              <div style={{ fontSize: '12px', color: '#666', marginBottom: '8px' }}>课程总数</div>
              <div style={{ fontSize: '24px', fontWeight: 'bold', marginBottom: '4px' }}>
                {dashboardData?.stats.totalCourses ?? 0}
              </div>
              <div style={{ fontSize: '12px', color: '#999' }}>
                已发布：{dashboardData?.stats.publishedCourses ?? 0}
              </div>
            </Card>
          </Col>
          <Col span={6}>
            <Card
              style={{
                borderRadius: '8px',
                boxShadow: '0 1px 2px rgba(0,0,0,0.1)',
                border: '1px solid #e8e8e8',
              }}
            >
              <div style={{ fontSize: '12px', color: '#666', marginBottom: '8px' }}>学生总数</div>
              <div style={{ fontSize: '24px', fontWeight: 'bold', marginBottom: '4px' }}>
                {dashboardData?.stats.totalStudents ?? 0}
              </div>
              <div style={{ fontSize: '12px', color: '#999' }}>
                活跃：{dashboardData?.stats.activeStudents ?? 0}
              </div>
            </Card>
          </Col>
          <Col span={6}>
            <Card
              style={{
                borderRadius: '8px',
                boxShadow: '0 1px 2px rgba(0,0,0,0.1)',
                border: '1px solid #e8e8e8',
              }}
            >
              <div style={{ fontSize: '12px', color: '#666', marginBottom: '8px' }}>课程发布率</div>
              <div style={{ fontSize: '24px', fontWeight: 'bold', marginBottom: '4px' }}>
                {dashboardData && dashboardData.stats.totalCourses > 0 
                  ? Math.round((dashboardData.stats.publishedCourses / dashboardData.stats.totalCourses) * 100)
                  : 0}%
              </div>
            </Card>
          </Col>
          <Col span={6}>
            <Card
              style={{
                borderRadius: '8px',
                boxShadow: '0 1px 2px rgba(0,0,0,0.1)',
                border: '1px solid #e8e8e8',
              }}
            >
              <div style={{ fontSize: '12px', color: '#666', marginBottom: '8px' }}>学生活跃率</div>
              <div style={{ fontSize: '24px', fontWeight: 'bold', marginBottom: '4px' }}>
                {dashboardData && dashboardData.stats.totalStudents > 0
                  ? Math.round((dashboardData.stats.activeStudents / dashboardData.stats.totalStudents) * 100)
                  : 0}%
              </div>
            </Card>
          </Col>
        </Row>

      {/* 中间图表区域：第一行2个卡片（柱状图+折线图） */}
      <Row gutter={[16, 16]} style={{ marginBottom: '16px' }}>
        <Col span={12}>
          <Card
            title="课程选课人数 TOP 8"
            style={{
              borderRadius: '8px',
              boxShadow: '0 1px 2px rgba(0,0,0,0.1)',
              border: '1px solid #e8e8e8',
            }}
          >
            <div
              ref={chartRef1}
              style={{ width: '100%', height: '200px', background: '#fafafa' }}
            />
          </Card>
        </Col>
        <Col span={12}>
          <Card
            title="近7天学习活跃度"
            style={{
              borderRadius: '8px',
              boxShadow: '0 1px 2px rgba(0,0,0,0.1)',
              border: '1px solid #e8e8e8',
            }}
          >
            <div
              ref={chartRef2}
              style={{ width: '100%', height: '200px', background: '#fafafa' }}
            />
          </Card>
        </Col>
      </Row>

      {/* 底部图表区域：第二行2个卡片（饼图+饼图） */}
      <Row gutter={[16, 16]}>
        <Col span={12}>
          <Card
            title="学生状态分布"
            style={{
              borderRadius: '8px',
              boxShadow: '0 1px 2px rgba(0,0,0,0.1)',
              border: '1px solid #e8e8e8',
            }}
          >
            <div
              ref={chartRef3}
              style={{ width: '100%', height: '200px', background: '#fafafa', display: 'flex', alignItems: 'center', justifyContent: 'center' }}
            />
          </Card>
        </Col>
        <Col span={12}>
          <Card
            title="课程分类分布"
            style={{
              borderRadius: '8px',
              boxShadow: '0 1px 2px rgba(0,0,0,0.1)',
              border: '1px solid #e8e8e8',
            }}
          >
            <div
              ref={chartRef4}
              style={{ width: '100%', height: '200px', background: '#fafafa', display: 'flex', alignItems: 'center', justifyContent: 'center' }}
            />
          </Card>
        </Col>
      </Row>
      </div>
    </Spin>
  );
};

export default Dashboard;