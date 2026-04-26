package main

import (
	"encoding/json"
	"fmt"
)

// Person 结构体定义
type Person struct {
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Email string `json:"email"`
}

// 
func NewPerson(name string, age int, email string) Person {
	return Person{
		Name:  name,
		Age:   age,
		Email: email,
	}
}

//
func PrintPerson(p Person) {
	// 打印结构体信息
	fmt.Println("=== Person 信息 ===")
	fmt.Printf("姓名: %s\n", p.Name)
	fmt.Printf("年龄: %d\n", p.Age)
	fmt.Printf("邮箱: %s\n", p.Email)
	
	// 转换为 JSON 格式
	jsonData, err := json.Marshal(p)
	if err != nil {
		fmt.Printf("JSON 转换错误: %v\n", err)
		return
	}
	
	// 打印 JSON 字符串
	fmt.Println("\n=== JSON 格式 ===")
	fmt.Println(string(jsonData))
	
	prettyJSON, err := json.MarshalIndent(p, "", "    ")
	if err == nil {
		fmt.Println("\n=== 美化 JSON 格式 ===")
		fmt.Println(string(prettyJSON))
	}
}

func main() {
	// 创建一个 Person 实例
	person := NewPerson("张三", 25, "zhangsan@example.com")
	
	// 调用 PrintPerson 函数打印信息
	PrintPerson(person)
	
	// 也可以创建其他实例测试
	fmt.Println("\n--- 另一个示例 ---")
	person2 := NewPerson("李四", 30, "lisi@example.com")
	PrintPerson(person2)
}