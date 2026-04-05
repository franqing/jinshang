import React, { useEffect, useRef, memo } from 'react';
import * as echarts from 'echarts';
import type { EChartsOption, ECharts } from 'echarts';

// 定义组件Props类型
interface EchartsComponentProps {
  option: EChartsOption; // echarts配置项
  width?: string | number; // 宽度，默认100%
  height?: string | number; // 高度，默认280px
  className?: string; // 自定义类名
  onChartReady?: (chart: ECharts) => void; // 图表初始化完成回调
}

// 封装echarts组件
const EchartsComponent: React.FC<EchartsComponentProps> = memo(({
  option,
  width = '100%',
  height = 280,
  className = '',
  onChartReady
}) => {
  // 用于挂载echarts的DOM节点
  const chartRef = useRef<HTMLDivElement>(null);
  // 存储echarts实例
  const chartInstance = useRef<ECharts | null>(null);

  // 初始化/更新图表
  useEffect(() => {
    // 没有DOM节点则返回
    if (!chartRef.current) return;

    // 初始化echarts实例
    if (!chartInstance.current) {
      chartInstance.current = echarts.init(chartRef.current);
      // 图表就绪回调
      onChartReady && onChartReady(chartInstance.current);
    }

    // 设置配置项
    chartInstance.current.setOption(option, true);

    // 自适应窗口大小
    const resizeHandler = () => {
      chartInstance.current?.resize();
    };
    window.addEventListener('resize', resizeHandler);

    // 组件卸载时销毁实例
    return () => {
      window.removeEventListener('resize', resizeHandler);
      chartInstance.current?.dispose();
      chartInstance.current = null;
    };
  }, [option, onChartReady]);

  // 渲染DOM
  return (
    <div
      ref={chartRef}
      style={{ width, height }}
      className={`${className} echarts-container`}
    />
  );
});

export default EchartsComponent;