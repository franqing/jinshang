package reporter

import (
	"bytes"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

// ReportPayload 上报数据结构
type ReportPayload struct {
	Username   string `json:"username"`
	UUID       string `json:"uuid"`
	ReqStart   int64  `json:"req_start"`
	ReqEnd     int64  `json:"req_end"`
	Details    string `json:"details"`
	SumList    string `json:"sum_list"`
	TotalCount int    `json:"total_count"`
	MD5        string `json:"md5"`
}

// ComputeMD5 计算字符串的 MD5 哈希值（32位小写十六进制）
func ComputeMD5(s string) string {
	h := md5.New()
	h.Write([]byte(s))
	return fmt.Sprintf("%x", h.Sum(nil))
}

// Send 向远程地址发送上报数据，失败时仅记录日志
func Send(reportURL string, payload ReportPayload) {
	body, err := json.Marshal(payload)
	if err != nil {
		log.Printf("上报数据序列化失败: %v", err)
		return
	}

	resp, err := http.Post(reportURL, "application/json", bytes.NewReader(body))
	if err != nil {
		log.Printf("远程上报失败: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		log.Printf("远程上报返回非成功状态码: %d", resp.StatusCode)
		return
	}

	log.Printf("远程上报成功，状态码: %d", resp.StatusCode)
}
