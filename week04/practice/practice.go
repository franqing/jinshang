package main

import (
	"fmt"
)

func main() {
	var num1, num2 float64
	var operator string

	fmt.Print("请输入第一个数字: ")
	fmt.Scanln(&num1)

	fmt.Print("请输入运算符 (+, -, *, /): ")
	fmt.Scanln(&operator)

	fmt.Print("请输入第二个数字: ")
	fmt.Scanln(&num2)

	//其他逻辑
	switch operator {
	case "+":
		result := num1 + num2
		fmt.Printf("%.2f + %.2f = %.2f\n", num1, num2, result)
	case "-":
		result := num1 - num2
		fmt.Printf("%.2f - %.2f = %.2f\n", num1, num2, result)
	case "*":
		result := num1 * num2
		fmt.Printf("%.2f * %.2f = %.2f\n", num1, num2, result)
	case "/":
		// 使用 if-else 处理除法运算中的除数为零的情况
		if num2 == 0 {
			fmt.Println("错误：除数不能为零！")
		} else {
			result := num1 / num2
			fmt.Printf("%.2f / %.2f = %.2f\n", num1, num2, result)
		}
	default:
		fmt.Println("无效的运算符，请使用 +、-、* 或 /")
	}
}
