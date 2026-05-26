package ossutil

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"path"
	"strings"
	"time"

	"logic-grpc-service/internal/config"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

// 仅允许的简历后缀，后端强校验。
var AllowedResumeExt = map[string]bool{
	".pdf":  true,
	".doc":  true,
	".docx": true,
}

// 简历文件头 MagicNumber 校验，拦截图片/压缩包/TXT 等伪装文件。
var resumeMagicNumbers = map[string][][]byte{
	".pdf":  {{0x25, 0x50, 0x44, 0x46}},                                       // %PDF
	".doc":  {{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1}},               // OLE2
	".docx": {{0x50, 0x4B, 0x03, 0x04}, {0x50, 0x4B, 0x05, 0x06}, {0x50, 0x4B, 0x07, 0x08}}, // ZIP
}

// VerifyResumeHeader 根据后缀比对头几个字节，拦截伪造文件。
func VerifyResumeHeader(ext string, head []byte) bool {
	magics, ok := resumeMagicNumbers[strings.ToLower(ext)]
	if !ok {
		return false
	}
	for _, m := range magics {
		if len(head) < len(m) {
			continue
		}
		match := true
		for i, b := range m {
			if head[i] != b {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

// OSSClient 包装 aliyun-oss-go-sdk，提供签名 URL 生成。
type OSSClient struct {
	cfg    config.OSSConfig
	bucket *oss.Bucket
}

// Cfg 暴露 OSS 配置（只读语义），用于上层校验 object_key 前缀等。
func (c *OSSClient) Cfg() config.OSSConfig { return c.cfg }

func New(cfg config.OSSConfig) (*OSSClient, error) {
	if cfg.Endpoint == "" || cfg.AccessKeyID == "" || cfg.AccessKeySecret == "" || cfg.Bucket == "" {
		return nil, fmt.Errorf("oss config missing: endpoint/ak/sk/bucket required")
	}
	client, err := oss.New(cfg.Endpoint, cfg.AccessKeyID, cfg.AccessKeySecret)
	if err != nil {
		return nil, fmt.Errorf("new oss client: %w", err)
	}
	bucket, err := client.Bucket(cfg.Bucket)
	if err != nil {
		return nil, fmt.Errorf("get bucket: %w", err)
	}
	return &OSSClient{cfg: cfg, bucket: bucket}, nil
}

// BuildResumeKey 生成简历对象 Key：resumes/{userID}/{ts}-{rand}{ext}
func (c *OSSClient) BuildResumeKey(userID int64, filename string) (string, error) {
	ext := strings.ToLower(path.Ext(filename))
	if !AllowedResumeExt[ext] {
		return "", fmt.Errorf("unsupported resume extension: %s", ext)
	}
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	key := fmt.Sprintf("%suser-%d/%d-%s%s",
		c.cfg.ResumePrefix,
		userID,
		time.Now().Unix(),
		hex.EncodeToString(buf),
		ext,
	)
	return key, nil
}

// SignUploadURL 返回 PUT 直传签名 URL，前端可直接上传到私有 Bucket。
func (c *OSSClient) SignUploadURL(objectKey, contentType string) (string, time.Time, error) {
	options := []oss.Option{}
	if contentType != "" {
		options = append(options, oss.ContentType(contentType))
	}
	expire := int64(c.cfg.UploadExpireSeconds)
	url, err := c.bucket.SignURL(objectKey, oss.HTTPPut, expire, options...)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sign upload url: %w", err)
	}
	return url, time.Now().Add(time.Duration(expire) * time.Second), nil
}

// SignDownloadURL 生成 GET 签名 URL，仅 HR/本人下载使用。
func (c *OSSClient) SignDownloadURL(objectKey string) (string, time.Time, error) {
	if objectKey == "" {
		return "", time.Time{}, fmt.Errorf("empty object key")
	}
	expire := int64(c.cfg.DownloadExpireSeconds)
	url, err := c.bucket.SignURL(objectKey, oss.HTTPGet, expire)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sign download url: %w", err)
	}
	return url, time.Now().Add(time.Duration(expire) * time.Second), nil
}
