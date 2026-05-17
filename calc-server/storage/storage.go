package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"calc-server/calculator"
)

// EnsureDir 确保结果存储目录存在
func EnsureDir(dir string) error {
	return os.MkdirAll(dir, 0755)
}

// SaveResults 将计算结果写入结果文件，返回文件名
func SaveResults(dir string, timestamp int64, fileResults map[string]*calculator.FileResult) (string, error) {
	filename := fmt.Sprintf("result_%d.txt", timestamp)
	fullPath := filepath.Join(dir, filename)

	// 按文件名升序排列
	names := make([]string, 0, len(fileResults))
	for name := range fileResults {
		names = append(names, name)
	}
	sort.Strings(names)

	var sb strings.Builder
	for _, name := range names {
		fr := fileResults[name]
		for _, expr := range fr.Expressions {
			sb.WriteString(fmt.Sprintf("%s=%d\n", expr.Raw, expr.Result))
		}
	}

	if err := os.WriteFile(fullPath, []byte(sb.String()), 0644); err != nil {
		return "", fmt.Errorf("写入结果文件失败: %w", err)
	}

	return filename, nil
}

// ListResultFiles 列出结果目录下所有 .txt 文件
func ListResultFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, err
	}

	var files []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".txt") {
			files = append(files, entry.Name())
		}
	}
	return files, nil
}

// ReadResultFile 读取结果文件内容
func ReadResultFile(dir, filename string) ([]byte, error) {
	fullPath := filepath.Join(dir, filename)
	return os.ReadFile(fullPath)
}

// ResultFileExists 检查结果文件是否存在
func ResultFileExists(dir, filename string) bool {
	fullPath := filepath.Join(dir, filename)
	_, err := os.Stat(fullPath)
	return err == nil
}
