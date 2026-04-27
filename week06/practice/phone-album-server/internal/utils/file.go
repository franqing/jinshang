package utils

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

// 允许的图片扩展名（小写，含点）
var allowedImageExt = map[string]struct{}{
	".jpg":  {},
	".jpeg": {},
	".png":  {},
	".gif":  {},
	".webp": {},
	".bmp":  {},
}

// 允许的 MIME 前缀
var allowedImageMIME = map[string]struct{}{
	"image/jpeg": {},
	"image/png":  {},
	"image/gif":  {},
	"image/webp": {},
	"image/bmp":  {},
}

// 校验上传文件是否为允许的图片类型 + 大小限制；返回归一化后的扩展名（如 .jpg）
//
// 三重校验：
//  1. 大小不超过 maxSize；
//  2. 扩展名在白名单内；
//  3. 读取前 512 字节用 http.DetectContentType 嗅探 MIME，避免改后缀绕过。
func ValidateImage(fh *multipart.FileHeader, maxSize int64) (string, error) {
	if fh == nil {
		return "", errors.New("文件不能为空")
	}
	if fh.Size <= 0 {
		return "", errors.New("文件不能为空")
	}
	if fh.Size > maxSize {
		return "", fmt.Errorf("文件大小超出限制 %d 字节", maxSize)
	}

	ext := strings.ToLower(filepath.Ext(fh.Filename))
	if _, ok := allowedImageExt[ext]; !ok {
		return "", errors.New("不支持的文件类型，仅允许 jpg/jpeg/png/gif/webp/bmp")
	}

	f, err := fh.Open()
	if err != nil {
		return "", fmt.Errorf("打开上传文件失败: %w", err)
	}
	defer f.Close()

	buf := make([]byte, 512)
	n, err := f.Read(buf)
	if err != nil && err != io.EOF {
		return "", fmt.Errorf("读取上传文件失败: %w", err)
	}
	mime := http.DetectContentType(buf[:n])
	mimeMain := strings.SplitN(mime, ";", 2)[0]
	if _, ok := allowedImageMIME[mimeMain]; !ok {
		return "", fmt.Errorf("文件实际类型不被允许: %s", mimeMain)
	}

	if ext == ".jpeg" {
		ext = ".jpg"
	}
	return ext, nil
}

// 把上传文件保存到 dir 目录，文件名使用 UUID + ext，防止重名覆盖与路径穿越
//
// 参数:
//   - fh: multipart 文件
//   - dir: 目标目录（相对或绝对均可，会自动 MkdirAll）
//   - ext: 已校验的扩展名（含点，如 .jpg）
//
// 返回: 落盘的相对文件名（不含目录），用于拼接访问 URL
func SaveUploadFile(fh *multipart.FileHeader, dir string, ext string) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("创建目录失败: %w", err)
	}

	name := uuid.NewString() + ext
	dst := filepath.Join(dir, name)

	src, err := fh.Open()
	if err != nil {
		return "", fmt.Errorf("打开上传文件失败: %w", err)
	}
	defer src.Close()

	out, err := os.Create(dst)
	if err != nil {
		return "", fmt.Errorf("创建目标文件失败: %w", err)
	}
	defer out.Close()

	if _, err := io.Copy(out, src); err != nil {
		_ = os.Remove(dst)
		return "", fmt.Errorf("写入文件失败: %w", err)
	}
	return name, nil
}
