package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

//完成三档阶梯计费
const (
	RuleVersion = "v1.0.0"

	Tier1Limit = 200.0
	Tier2Limit = 400.0

	Tier1Price = 0.5
	Tier2Price = 0.8
	Tier3Price = 1.2

	PeakFactor   = 1.10
	ValleyFactor = 0.80
)

//完成系统初始化并打印
func init() {
	fmt.Println("计费规则版本号:", RuleVersion)
	fmt.Println("系统初始化时间:", time.Now().Format("2006-01-02 15:04:05"))
}

//调用统一入口函数
func main() {
	runBillingFlow()
}

//完成输入、计算、输出完整流程
func runBillingFlow() {
	reader := bufio.NewReader(os.Stdin)

	usage, err := promptUsage(reader)
	if err != nil {
		fmt.Println("输入错误:", err)
		return
	}

	timeStr, err := promptTime(reader)
	if err != nil {
		fmt.Println("输入错误:", err)
		return
	}

	t, err := parseHourMinute(timeStr)
	if err != nil {
		fmt.Println("时间格式错误:", err)
		return
	}

	finalFee := calculateFinalFee(usage, t)

	fmt.Println("--- 账单明细 ---")
	fmt.Printf("当前用电：%.2f 度\n", usage)
	fmt.Printf("当前时段：%s 点\n", timeStr)
	fmt.Printf("最终电费：%.2f 元\n", finalFee)
}

//完成用电量输入
func promptUsage(reader *bufio.Reader) (float64, error) {
	fmt.Print("请输入用电量(度，例如 400.00)：")
	line, err := reader.ReadString('\n')
	if err != nil && len(strings.TrimSpace(line)) == 0 {
		return 0, err
	}
	line = strings.TrimSpace(line)

	usage, err := strconv.ParseFloat(line, 64)
	if err != nil {
		return 0, fmt.Errorf("用电量必须是数字")
	}
	if usage < 0 {
		return 0, fmt.Errorf("用电量不能为负数")
	}
	return usage, nil
}

//完成用电时段输入
func promptTime(reader *bufio.Reader) (string, error) {
	fmt.Print("请输入用电时段(HH:MM，例如 14:00)：")
	line, err := reader.ReadString('\n')
	if err != nil && len(strings.TrimSpace(line)) == 0 {
		return "", err
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return "", fmt.Errorf("时间不能为空")
	}
	return line, nil
}

//完成用电时段解析
func parseHourMinute(s string) (time.Time, error) {
	return time.Parse("15:04", s)
}

//完成基础电费计算
func calculateBaseFee(usage float64) float64 {
	if usage <= Tier1Limit {
		return usage * Tier1Price
	}

	if usage <= Tier2Limit {
		tier1Cost := Tier1Limit * Tier1Price
		tier2Cost := (usage - Tier1Limit) * Tier2Price
		return tier1Cost + tier2Cost
	}

	tier1Cost := Tier1Limit * Tier1Price
	tier2Cost := (Tier2Limit - Tier1Limit) * Tier2Price
	tier3Cost := (usage - Tier2Limit) * Tier3Price
	return tier1Cost + tier2Cost + tier3Cost
}

//完成峰谷时段判断
func isPeakHour(t time.Time) bool {
	hour := t.Hour()
	return hour >= 8 && hour < 22
}

//完成最终电费计算
func calculateFinalFee(usage float64, t time.Time) float64 {
	base := calculateBaseFee(usage)
	if isPeakHour(t) {
		return base * PeakFactor
	}
	return base * ValleyFactor
}
