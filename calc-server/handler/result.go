package handler

import (
	"net/http"
	"path/filepath"

	"calc-server/storage"
)

// ResultListHandler 处理 GET /api/result/list
type ResultListHandler struct {
	ResultsDir string
}

type resultListResponse struct {
	Files []string `json:"files"`
}

func (h *ResultListHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	files, err := storage.ListResultFiles(h.ResultsDir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list files")
		return
	}

	writeJSON(w, http.StatusOK, resultListResponse{Files: files})
}

// ResultDetailHandler 处理 GET /api/result/detail
type ResultDetailHandler struct {
	ResultsDir string
}

func (h *ResultDetailHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	fileid := r.URL.Query().Get("fileid")
	if fileid == "" {
		writeError(w, http.StatusBadRequest, "fileid is required")
		return
	}

	// 防止路径穿越，仅允许文件名
	fileid = filepath.Base(fileid)

	if !storage.ResultFileExists(h.ResultsDir, fileid) {
		writeError(w, http.StatusNotFound, "file not found")
		return
	}

	content, err := storage.ReadResultFile(h.ResultsDir, fileid)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to read file")
		return
	}

	download := r.URL.Query().Get("download")
	if download == "1" {
		w.Header().Set("Content-Disposition", "attachment; filename="+fileid)
		w.Header().Set("Content-Type", "application/octet-stream")
	} else {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	}

	w.WriteHeader(http.StatusOK)
	w.Write(content)
}
