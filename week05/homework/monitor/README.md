# 服务健康探测器

## 作者信息
- 学校： 华中师范大学
- 姓名： 樊莞芹
- 学号： 2023214528

## 完成功能
- 支持通过JSON配置文件定义监控目标，包括HTTP和TCP探测。
- 高并发探测，使用Go协程并行执行。
- 超时控制，避免阻塞。
- 重试机制，支持retry_count字段。
- 数据聚合，使用channel和sync.WaitGroup确保安全和完整性。
- 生成智能报表，包括成功率、响应时间统计、最慢服务。
- 命令行参数支持：--config, --timeout, -v。
- 并发性能展示：每个探测任务加入1秒sleep。
- 单元测试：测试HTTP和TCP探测函数。

## 遇到问题及解决
1. **并发数据竞态**：使用channel传递结果，避免共享状态。
2. **等待所有任务完成**：使用sync.WaitGroup确保所有goroutine结束后关闭channel。
3. **超时控制**：在HTTP client和TCP dial中使用Timeout。
4. **重试逻辑**：在probe函数中循环重试，最多retry_count次。
5. **响应时间计算**：在开始时记录时间，结束后计算duration。
6. **报告生成**：计算统计数据，写入文件。
7. **单元测试**：测试probeHTTP和probeTCP函数，使用httpbin.org作为测试端点。