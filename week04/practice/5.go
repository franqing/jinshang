package main

import (
	"fmt"
)

func Huiwen(x int) bool {
	if x < 0 {
		return false
	}

	str := fmt.Sprintf("%d", x)
	for i := 0; i < len(str)/2; i++ {
		if str[i] != str[len(str)-1-i] {
			return false
		}
	}
	return true
}

func main() {
	var x int
	fmt.Print("请输入一个整数: ")
	fmt.Scanln(&x)

	if Huiwen(x) {
		fmt.Printf("true")
	} else {
		fmt.Printf("flase")
	}
}
