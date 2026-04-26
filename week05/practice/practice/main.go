package main

import "fmt"

func main() {
	// 定义两个初始切片
	slice1 := []int{1, 2, 3, 4}
	slice2 := []int{3, 4, 5, 6}

	// 拼接切片
	combinedSlice := append(slice1, slice2...)

	// 去重操作
	uniqueSlice := removeDuplicates(combinedSlice)

	// 打印结果
	fmt.Println(uniqueSlice)
}

// removeDuplicates 函数用于去除切片中的重复元素
func removeDuplicates(slice []int) []int {
	seen := make(map[int]bool)
	result := []int{}

	for _, val := range slice {
		if !seen[val] {
			seen[val] = true
			result = append(result, val)
		}
	}

	return result
}