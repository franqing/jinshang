package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"file-share-backend/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		getEnv("DB_USER", "root"),
		getEnv("DB_PASSWORD", "root"),
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_PORT", "3306"),
		getEnv("DB_NAME", "file_share_db"),
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}
	if err := db.AutoMigrate(&models.FileRecord{}); err != nil {
		log.Fatalf("迁移失败: %v", err)
	}

	uploadDir := getEnv("UPLOAD_DIR", "./uploads")
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		log.Fatalf("创建上传目录失败: %v", err)
	}

	r := gin.Default()
	r.Use(corsMiddleware())

	r.StaticFS("/uploads", http.Dir(uploadDir))

	r.POST("/api/file/upload", func(c *gin.Context) {
		fh, err := c.FormFile("file")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "缺少表单字段 file"})
			return
		}
		ext := filepath.Ext(fh.Filename)
		stored := uuid.New().String() + ext
		relPath := filepath.Join(uploadDir, stored)
		if err := c.SaveUploadedFile(fh, relPath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "保存文件失败"})
			return
		}

		mime := fh.Header.Get("Content-Type")
		if mime == "" {
			mime = "application/octet-stream"
		}
		rec := models.FileRecord{
			FileName:   fh.Filename,
			StoredName: stored,
			FilePath:   relPath,
			FileSize:   fh.Size,
			FileType:   mime,
			UploadTime: time.Now(),
		}
		if err := db.Create(&rec).Error; err != nil {
			_ = os.Remove(relPath)
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "写入数据库失败"})
			return
		}

		accessURL := "/uploads/" + strings.ReplaceAll(stored, "\\", "/")
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "上传成功",
			"data": gin.H{
				"id":           rec.ID,
				"fileName":     rec.FileName,
				"storedName":   rec.StoredName,
				"fileSize":     rec.FileSize,
				"fileType":     rec.FileType,
				"uploadTime":   rec.UploadTime,
				"accessURL":    accessURL,
				"relativePath": filepath.ToSlash(filepath.Join("uploads", stored)),
			},
		})
	})

	r.GET("/api/file/list", func(c *gin.Context) {
		var list []models.FileRecord
		if err := db.Order("upload_time desc").Find(&list).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "查询失败"})
			return
		}
		out := make([]gin.H, 0, len(list))
		for _, item := range list {
			stored := strings.ReplaceAll(item.StoredName, "\\", "/")
			out = append(out, gin.H{
				"id":           item.ID,
				"fileName":     item.FileName,
				"storedName":   item.StoredName,
				"filePath":     filepath.ToSlash(item.FilePath),
				"fileSize":     item.FileSize,
				"fileType":     item.FileType,
				"uploadTime":   item.UploadTime,
				"accessURL":    "/uploads/" + stored,
			})
		}
		c.JSON(http.StatusOK, gin.H{"success": true, "data": out})
	})

	r.POST("/api/file/delete", func(c *gin.Context) {
		var body struct {
			ID uint `json:"id"`
		}
		if err := c.ShouldBindJSON(&body); err != nil || body.ID == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "请提供有效的文件 id"})
			return
		}
		var rec models.FileRecord
		if err := db.First(&rec, body.ID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "记录不存在"})
			return
		}
		if err := db.Delete(&rec).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "删除数据库记录失败"})
			return
		}
		_ = os.Remove(rec.FilePath)
		c.JSON(http.StatusOK, gin.H{"success": true, "message": "删除成功"})
	})

	addr := ":" + getEnv("PORT", "8080")
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}

func getEnv(key, fallback string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	return v
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
