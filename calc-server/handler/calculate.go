package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"calc-server/calculator"
	"calc-server/reporter"
	"calc-server/storage"
)

// CalculateResponse 计算接口的响应结构
type CalculateResponse struct {
	ReqStart   int64             `json:"req_start"`
	ReqEnd     int64             `json:"req_end"`
	Details    map[string]string `json:"details"`
	SumList    string            `json:"sum_list"`
	TotalCount int               `json:"total_count"`
	ResultFile string            `json:"result_file"`
}

// fileTask 并发计算任务结果
type fileTask struct {
	result *calculator.FileResult
	err    error
}

// CalculateHandler 处理 POST /api/calculate
type CalculateHandler struct {
	ResultsDir string
	ReportURL  string
}

func (h *CalculateHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	reqStart := time.Now().UnixMilli()

	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	username := r.FormValue("username")
	uuid := r.FormValue("uuid")
	if username == "" || uuid == "" {
		writeError(w, http.StatusBadRequest, "username and uuid are required")
		return
	}

	// 解析 multipart 表单，最大 32MB
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "failed to parse form")
		return
	}

	files := r.MultipartForm.File["files"]
	if len(files) == 0 {
		writeError(w, http.StatusBadRequest, "no files uploaded")
		return
	}

	// 并发处理每个文件
	resultCh := make(chan fileTask, len(files))
	var wg sync.WaitGroup

	for _, fh := range files {
		wg.Add(1)
		go func(filename string, fh_ *multipart.FileHeader) {
			defer wg.Done()

			f, err := fh_.Open()
			if err != nil {
				resultCh <- fileTask{err: fmt.Errorf("invalid expression in file: %s", filename)}
				return
			}
			defer f.Close()

			content, err := io.ReadAll(f)
			if err != nil {
				resultCh <- fileTask{err: fmt.Errorf("invalid expression in file: %s", filename)}
				return
			}

			res, err := calculator.ParseAndCalculate(filename, string(content))
			resultCh <- fileTask{result: res, err: err}
		}(fh.Filename, fh)
	}

	// 等待所有 goroutine 完成后关闭 channel
	go func() {
		wg.Wait()
		close(resultCh)
	}()

	// 收集结果
	fileResults := make(map[string]*calculator.FileResult)
	for task := range resultCh {
		if task.err != nil {
			writeError(w, http.StatusBadRequest, task.err.Error())
			return
		}
		fileResults[task.result.FileName] = task.result
	}

	reqEnd := time.Now().UnixMilli()

	// 构建 details 和统计数据
	details, sumList, totalCount := buildSummary(fileResults)

	// 保存结果文件
	resultFile, err := storage.SaveResults(h.ResultsDir, reqStart, fileResults)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save result file")
		return
	}

	// 序列化 details 为 JSON 字符串（用于上报和 MD5 计算）
	detailsJSON, _ := marshalDetailsOrdered(fileResults)
	md5Hash := reporter.ComputeMD5(detailsJSON)

	// 异步上报
	go reporter.Send(h.ReportURL, reporter.ReportPayload{
		Username:   username,
		UUID:       uuid,
		ReqStart:   reqStart,
		ReqEnd:     reqEnd,
		Details:    detailsJSON,
		SumList:    sumList,
		TotalCount: totalCount,
		MD5:        md5Hash,
	})

	// 返回响应
	resp := CalculateResponse{
		ReqStart:   reqStart,
		ReqEnd:     reqEnd,
		Details:    details,
		SumList:    sumList,
		TotalCount: totalCount,
		ResultFile: resultFile,
	}

	writeJSON(w, http.StatusOK, resp)
}

// buildSummary 构建 details map、sum_list 和 total_count
func buildSummary(fileResults map[string]*calculator.FileResult) (map[string]string, string, int) {
	names := make([]string, 0, len(fileResults))
	for name := range fileResults {
		names = append(names, name)
	}
	sort.Strings(names)

	details := make(map[string]string, len(fileResults))
	sumParts := make([]string, 0, len(fileResults))
	totalCount := 0

	for _, name := range names {
		fr := fileResults[name]
		parts := make([]string, len(fr.Expressions))
		for i, expr := range fr.Expressions {
			parts[i] = strconv.Itoa(expr.Result)
		}
		details[name] = strings.Join(parts, ",")
		sumParts = append(sumParts, strconv.Itoa(fr.Sum))
		totalCount += len(fr.Expressions)
	}

	return details, strings.Join(sumParts, ","), totalCount
}

// marshalDetailsOrdered 按文件名升序序列化 details 为 JSON 字符串
func marshalDetailsOrdered(fileResults map[string]*calculator.FileResult) (string, error) {
	names := make([]string, 0, len(fileResults))
	for name := range fileResults {
		names = append(names, name)
	}
	sort.Strings(names)

	ordered := make(map[string]string, len(fileResults))
	for _, name := range names {
		fr := fileResults[name]
		parts := make([]string, len(fr.Expressions))
		for i, expr := range fr.Expressions {
			parts[i] = strconv.Itoa(expr.Result)
		}
		ordered[name] = strings.Join(parts, ",")
	}

	b, err := json.Marshal(ordered)
	return string(b), err
}
