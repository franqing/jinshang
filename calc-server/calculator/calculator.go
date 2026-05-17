package calculator

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

// Expression 表示一个算术表达式及其结果
type Expression struct {
	Raw    string
	Result int
}

// FileResult 表示单个文件的计算结果
type FileResult struct {
	FileName    string
	Expressions []Expression
	Sum         int
}

// ParseAndCalculate 解析并计算文件内容中的所有表达式
func ParseAndCalculate(filename, content string) (*FileResult, error) {
	scanner := bufio.NewScanner(strings.NewReader(content))
	result := &FileResult{FileName: filename}

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		expr, err := parseExpression(line)
		if err != nil {
			return nil, fmt.Errorf("invalid expression in file: %s", filename)
		}

		result.Expressions = append(result.Expressions, expr)
		result.Sum += expr.Result
	}

	return result, nil
}

// parseExpression 解析单行算术表达式，支持负数操作数
func parseExpression(line string) (Expression, error) {
	ops := []byte{'+', '-', '*', '/'}

	// 从第二个字符开始查找运算符（跳过可能的负号前缀）
	for i := 1; i < len(line); i++ {
		ch := line[i]
		for _, op := range ops {
			if ch == op {
				leftStr := line[:i]
				rightStr := line[i+1:]

				left, err1 := strconv.Atoi(leftStr)
				right, err2 := strconv.Atoi(rightStr)
				if err1 != nil || err2 != nil {
					continue
				}

				result, err := calculate(left, op, right)
				if err != nil {
					return Expression{}, err
				}

				return Expression{
					Raw:    line,
					Result: result,
				}, nil
			}
		}
	}

	return Expression{}, fmt.Errorf("无法解析表达式: %s", line)
}

func calculate(left int, op byte, right int) (int, error) {
	switch op {
	case '+':
		return left + right, nil
	case '-':
		return left - right, nil
	case '*':
		return left * right, nil
	case '/':
		if right == 0 {
			return 0, fmt.Errorf("除数不能为零")
		}
		return left / right, nil
	}
	return 0, fmt.Errorf("不支持的运算符: %c", op)
}
