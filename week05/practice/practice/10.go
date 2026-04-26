package main

import "fmt"

func main() {
	// 测试字符串
	str := "abcaabbc123321"
	
	// 统计字符出现次数
	charCount := countCharacters(str)
	
	
	maxChar, maxCount := findMaxChar(charCount)
	
	// 打印结果
	fmt.Printf("字符串: %s\n", str)
	fmt.Printf("字符统计: %v\n", charCount)
	fmt.Printf("出现次数最多的字符是 '%c'，出现了 %d 次\n", maxChar, maxCount)
}

// countCharacters 统计字符串中每个字符出现的次数
func countCharacters(s string) map[rune]int {
	countMap := make(map[rune]int)
	
	for _, char := range s {
		countMap[char]++
	}
	
	return countMap
}

// findMaxChar 找出出现次数最多的字符及其次数
func findMaxChar(charMap map[rune]int) (rune, int) {
	var maxChar rune
	maxCount := 0
	
	for char, count := range charMap {
		if count > maxCount {
			maxCount = count
			maxChar = char
		}
	}
	
	return maxChar, maxCount
}