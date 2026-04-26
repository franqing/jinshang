package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"time"
)

// LogLevel 定义日志级别类型
type LogLevel int

const (
	// DEBUG 调试级别
	DEBUG LogLevel = iota
	// INFO 信息级别
	INFO
	// WARNING 警告级别
	WARNING
	// ERROR 错误级别
	ERROR
)

// String 将日志级别转换为字符串
func (l LogLevel) String() string {
	switch l {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARNING:
		return "WARNING"
	case ERROR:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// ParseLogLevel 将字符串解析为日志级别
func ParseLogLevel(level string) LogLevel {
	switch level {
	case "DEBUG":
		return DEBUG
	case "INFO":
		return INFO
	case "WARNING":
		return WARNING
	case "ERROR":
		return ERROR
	default:
		return INFO
	}
}

// Logger 自定义日志记录器结构
type Logger struct {
	level      LogLevel
	writer     io.Writer
	fileWriter *os.File
	useFile    bool
}

// NewLogger 创建新的日志记录器
func NewLogger(level LogLevel, output string) (*Logger, error) {
	l := &Logger{
		level: level,
	}

	if output == "console" || output == "" {
		l.writer = os.Stdout
		l.useFile = false
	} else {
		// 打开或创建日志文件
		file, err := os.OpenFile(output, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			return nil, fmt.Errorf("无法打开日志文件 %s: %v", output, err)
		}
		l.fileWriter = file
		l.writer = file
		l.useFile = true
	}

	return l, nil
}

// Close 关闭日志记录器，释放资源
func (l *Logger) Close() error {
	if l.useFile && l.fileWriter != nil {
		return l.fileWriter.Close()
	}
	return nil
}

// formatMessage 格式化日志消息
func (l *Logger) formatMessage(level LogLevel, format string, v ...interface{}) string {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	message := fmt.Sprintf(format, v...)
	return fmt.Sprintf("[%s] [%s] %s", timestamp, level.String(), message)
}

// log 内部日志记录方法
func (l *Logger) log(level LogLevel, format string, v ...interface{}) {
	// 只有当前日志级别大于等于设置的级别时才记录
	if level < l.level {
		return
	}
	
	message := l.formatMessage(level, format, v...)
	fmt.Fprintln(l.writer, message)
}

// Debug 记录 DEBUG 级别日志
func (l *Logger) Debug(format string, v ...interface{}) {
	l.log(DEBUG, format, v...)
}

// Info 记录 INFO 级别日志
func (l *Logger) Info(format string, v ...interface{}) {
	l.log(INFO, format, v...)
}

// Warning 记录 WARNING 级别日志
func (l *Logger) Warning(format string, v ...interface{}) {
	l.log(WARNING, format, v...)
}

// Error 记录 ERROR 级别日志
func (l *Logger) Error(format string, v ...interface{}) {
	l.log(ERROR, format, v...)
}

// SetLevel 动态设置日志级别
func (l *Logger) SetLevel(level LogLevel) {
	l.level = level
}

func main() {
	// 定义命令行参数
	var (
		logLevel  = flag.String("level", "INFO", "日志级别: DEBUG, INFO, WARNING, ERROR")
		logOutput = flag.String("output", "console", "输出位置: console 或 文件路径")
	)
	
	// 解析命令行参数
	flag.Parse()
	
	// 创建日志记录器
	logger, err := NewLogger(ParseLogLevel(*logLevel), *logOutput)
	if err != nil {
		log.Fatalf("创建日志记录器失败: %v", err)
	}
	defer logger.Close()
	
	// 打印配置信息
	fmt.Printf("日志记录器已启动\n")
	fmt.Printf("日志级别: %s\n", ParseLogLevel(*logLevel).String())
	fmt.Printf("输出位置: %s\n", *logOutput)
	fmt.Println(strings.Repeat("-", 50))
	
	// 测试不同级别的日志
	logger.Debug("这是一条调试信息，变量值: %d", 42)
	logger.Info("用户 %s 登录系统", "admin")
	logger.Warning("磁盘使用率已达到 %d%%", 85)
	logger.Error("无法连接到数据库: %s", "connection timeout")
	
	// 演示动态修改日志级别
	fmt.Println("\n将日志级别改为 DEBUG...")
	logger.SetLevel(DEBUG)
	
	logger.Debug("现在可以看到调试信息了")
	logger.Info("这条信息依然可见")
	
	// 演示循环记录日志
	fmt.Println("\n记录多条日志...")
	for i := 1; i <= 3; i++ {
		logger.Info("处理第 %d 个任务", i)
		time.Sleep(100 * time.Millisecond) // 模拟处理时间，以便观察时间戳变化
	}
	
	logger.Info("程序执行完成")
}