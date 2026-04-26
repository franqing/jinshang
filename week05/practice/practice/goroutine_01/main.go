package main

import (
	"fmt"
	"sync"
	"time"
)

// 生成整数切片，值从0到9999
func generateSlice() []int {
	nums := make([]int, 10000)
	for i := 0; i < 10000; i++ {
		nums[i] = i
	}
	return nums
}

// 方法1：开启10000个协程计算
func sumWith10000Goroutines(nums []int) int64 {
	var wg sync.WaitGroup
	var mu sync.Mutex
	var totalSum int64

	// 每个协程处理一个元素
	for i := 0; i < len(nums); i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			// 计算平方
			square := int64(nums[idx] * nums[idx])
			// 加锁保护共享变量
			mu.Lock()
			totalSum += square
			mu.Unlock()
			// 休眠5毫秒
			time.Sleep(time.Millisecond * 5)
		}(i)
	}

	wg.Wait()
	return totalSum
}

// 方法2：开启10个协程计算
func sumWith10Goroutines(nums []int) int64 {
	var wg sync.WaitGroup
	// 使用channel收集结果
	resultChan := make(chan int64, 10)

	// 计算每个部分的大小
	partSize := len(nums) / 10

	// 启动10个协程
	for i := 0; i < 10; i++ {
		wg.Add(1)
		start := i * partSize
		end := start + partSize
		// 最后一个协程处理剩余的所有元素
		if i == 9 {
			end = len(nums)
		}

		go func(start, end int) {
			defer wg.Done()
			var partSum int64
			// 计算当前部分的平方和
			for j := start; j < end; j++ {
				partSum += int64(nums[j] * nums[j])
			}
			// 休眠5毫秒
			time.Sleep(time.Millisecond * 5)
			// 将结果发送到channel
			resultChan <- partSum
		}(start, end)
	}

	// 等待所有协程完成
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// 汇总所有部分的和
	var totalSum int64
	for partSum := range resultChan {
		totalSum += partSum
	}

	return totalSum
}

func main() {
	nums := generateSlice()

	// 验证正确结果（使用普通循环计算）
	var expectedSum int64
	for i := 0; i < len(nums); i++ {
		expectedSum += int64(nums[i] * nums[i])
	}
	fmt.Printf("期望结果（平方和）: %d\n", expectedSum)

	// 方法1：使用10000个协程
	start := time.Now()
	sum1 := sumWith10000Goroutines(nums)
	elapsed1 := time.Since(start)
	fmt.Printf("10000个协程计算结果: %d, 耗时: %v\n", sum1, elapsed1)

	// 方法2：使用10个协程
	start = time.Now()
	sum2 := sumWith10Goroutines(nums)
	elapsed2 := time.Since(start)
	fmt.Printf("10个协程计算结果: %d, 耗时: %v\n", sum2, elapsed2)

	// 验证结果是否正确
	if sum1 == expectedSum && sum2 == expectedSum {
		fmt.Println("两种方法计算结果都正确！")
	} else {
		fmt.Println("计算结果错误！")
	}
}