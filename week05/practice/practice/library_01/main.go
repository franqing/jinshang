package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode"
)

func main() {
	// 定义命令行参数
	filePath := flag.String("file", "", "指定要处理的文件路径")
	operation := flag.String("operation", "", "指定操作类型: count, convert, upper, lower, reverse, wordcount")
	outputPath := flag.String("output", "", "指定输出文件路径（可选，不指定则输出到控制台）")
	
	flag.Parse()

	// 验证必需参数
	if *filePath == "" {
		fmt.Fprintln(os.Stderr, "错误: 必须指定文件路径 (-file)")
		flag.Usage()
		os.Exit(1)
	}

	if *operation == "" {
		fmt.Fprintln(os.Stderr, "错误: 必须指定操作类型 (-operation)")
		flag.Usage()
		os.Exit(1)
	}

	// 读取输入文件
	content, err := readFile(*filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "读取文件失败: %v\n", err)
		os.Exit(1)
	}

	// 执行操作
	var result string
	switch strings.ToLower(*operation) {
	case "count":
		result = countOperation(content)
	case "convert":
		result = convertOperation(content)
	case "upper":
		result = upperOperation(content)
	case "lower":
		result = lowerOperation(content)
	case "reverse":
		result = reverseOperation(content)
	case "wordcount":
		result = wordCountOperation(content)
	default:
		fmt.Fprintf(os.Stderr, "错误: 不支持的操作类型 '%s'\n", *operation)
		fmt.Fprintln(os.Stderr, "支持的操作: count, convert, upper, lower, reverse, wordcount")
		os.Exit(1)
	}

	// 输出结果
	if *outputPath != "" {
		err = writeFile(*outputPath, result)
		if err != nil {
			fmt.Fprintf(os.Stderr, "写入文件失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("结果已保存到: %s\n", *outputPath)
	} else {
		fmt.Println(result)
	}
}

// readFile 读取文件内容
func readFile(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	content, err := io.ReadAll(file)
	if err != nil {
		return "", err
	}

	return string(content), nil
}

// writeFile 写入内容到文件
func writeFile(path string, content string) error {
	return os.WriteFile(path, []byte(content), 0644)
}

// countOperation 统计文件字符数、行数、单词数
func countOperation(content string) string {
	lines := strings.Split(content, "\n")
	lineCount := len(lines)
	
	// 统计字符数（包括换行符）
	charCount := len([]rune(content))
	
	// 统计单词数
	words := strings.Fields(content)
	wordCount := len(words)
	
	// 统计字节数
	byteCount := len(content)
	
	result := fmt.Sprintf("文件统计信息:\n")
	result += fmt.Sprintf("字节数: %d\n", byteCount)
	result += fmt.Sprintf("字符数: %d\n", charCount)
	result += fmt.Sprintf("单词数: %d\n", wordCount)
	result += fmt.Sprintf("行数: %d\n", lineCount)
	
	return result
}

// convertOperation 转换数字格式（将文本中的数字在十进制、二进制、十六进制间转换）
func convertOperation(content string) string {
	var result strings.Builder
	
	scanner := bufio.NewScanner(strings.NewReader(content))
	scanner.Split(bufio.ScanWords)
	
	for scanner.Scan() {
		word := scanner.Text()
		
		// 尝试解析为十进制数字
		if num, err := strconv.ParseInt(word, 10, 64); err == nil {
			result.WriteString(fmt.Sprintf("十进制: %d -> 二进制: %b, 十六进制: %x\n", num, num, num))
			continue
		}
		
		// 尝试解析为二进制数字
		if strings.HasPrefix(word, "0b") || strings.HasPrefix(word, "0B") {
			if num, err := strconv.ParseInt(word[2:], 2, 64); err == nil {
				result.WriteString(fmt.Sprintf("二进制: %s -> 十进制: %d, 十六进制: %x\n", word, num, num))
				continue
			}
		}
		
		// 尝试解析为十六进制数字
		if strings.HasPrefix(word, "0x") || strings.HasPrefix(word, "0X") {
			if num, err := strconv.ParseInt(word[2:], 16, 64); err == nil {
				result.WriteString(fmt.Sprintf("十六进制: %s -> 十进制: %d, 二进制: %b\n", word, num, num))
				continue
			}
		}
		
		// 非数字内容，原样保留
		result.WriteString(word + " ")
	}
	
	return result.String()
}

// upperOperation 将文本转为大写
func upperOperation(content string) string {
	return strings.ToUpper(content)
}

// lowerOperation 将文本转为小写
func lowerOperation(content string) string {
	return strings.ToLower(content)
}

// reverseOperation 反转文本内容
func reverseOperation(content string) string {
	runes := []rune(content)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]  // 修正：应该是 runes[i] 而不是 runes[i+j]
	}
	return string(runes)
}

// wordCountOperation 统计每个单词出现的频率
func wordCountOperation(content string) string {
	wordFreq := make(map[string]int)
	
	// 分词并统计
	scanner := bufio.NewScanner(strings.NewReader(content))
	scanner.Split(bufio.ScanWords)
	
	for scanner.Scan() {
		word := strings.ToLower(scanner.Text())
		// 去除标点符号
		word = strings.TrimFunc(word, func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsNumber(r)
		})
		if word != "" {
			wordFreq[word]++
		}
	}
	
	// 构建结果
	var result strings.Builder
	result.WriteString("单词频率统计:\n")
	result.WriteString("单词\t频率\n")
	result.WriteString("----------------\n")
	
	for word, count := range wordFreq {
		result.WriteString(fmt.Sprintf("%s\t%d\n", word, count))
	}
	
	return result.String()
}