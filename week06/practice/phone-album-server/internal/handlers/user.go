package handlers

import (
	"errors"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"phone-album-server/internal/config"
	"phone-album-server/internal/database"
	"phone-album-server/internal/models"
	"phone-album-server/internal/utils"
)

// 注册 POST /api/v1/register  (multipart/form-data)
//
// 表单字段:
//   - username (必填)
//   - password (必填)
//   - avatar   (必填, 图片文件)
//
// 头像处理:
//   - 三重校验（扩展名 + MIME + 大小 ≤ 5MB）
//   - UUID 重命名落盘到 uploads/avatars/，DB 存 /uploads/avatars/<uuid>.ext
func Register(c *gin.Context) {
	username := strings.TrimSpace(c.PostForm("username"))
	password := c.PostForm("password")

	if username == "" || password == "" {
		utils.Fail(c, http.StatusBadRequest, "username 和 password 不能为空")
		return
	}
	if len(username) < 3 || len(username) > 32 {
		utils.Fail(c, http.StatusBadRequest, "username 长度需在 3-32 之间")
		return
	}
	if len(password) < 6 || len(password) > 64 {
		utils.Fail(c, http.StatusBadRequest, "password 长度需在 6-64 之间")
		return
	}

	cfg := config.Get()
	fh, err := c.FormFile("avatar")
	if err != nil {
		utils.Fail(c, http.StatusBadRequest, "缺少头像文件 avatar")
		return
	}
	ext, err := utils.ValidateImage(fh, cfg.AvatarMaxSize)
	if err != nil {
		utils.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	db := database.DB()
	var exists models.User
	if err := db.Where("username = ?", username).First(&exists).Error; err == nil {
		utils.Fail(c, http.StatusConflict, "该用户名已被注册")
		return
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		utils.Fail(c, http.StatusInternalServerError, "数据库查询失败")
		return
	}

	avatarDir := filepath.Join(cfg.UploadDir, "avatars")
	fileName, err := utils.SaveUploadFile(fh, avatarDir, ext)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	// 用 / 作为 URL 分隔符，避免 Windows 反斜杠
	avatarURL := "/" + strings.ReplaceAll(filepath.ToSlash(filepath.Join(cfg.UploadDir, "avatars", fileName)), "\\", "/")

	hashed, err := utils.HashPassword(password)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "密码加密失败")
		return
	}

	user := models.User{
		Username:     username,
		PasswordHash: hashed,
		AvatarURL:    avatarURL,
	}
	if err := db.Create(&user).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "注册失败: "+err.Error())
		return
	}

	utils.OK(c, gin.H{
		"id":         user.ID,
		"username":   user.Username,
		"avatar_url": user.AvatarURL,
	})
}

type loginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// 登录 POST /api/v1/login (application/json)
// 校验密码哈希后签发 JWT
func Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, http.StatusBadRequest, "请求体格式错误: "+err.Error())
		return
	}

	var user models.User
	err := database.DB().Where("username = ?", req.Username).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		utils.Fail(c, http.StatusUnauthorized, "用户名或密码错误")
		return
	}
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "数据库查询失败")
		return
	}
	if !utils.CheckPassword(user.PasswordHash, req.Password) {
		utils.Fail(c, http.StatusUnauthorized, "用户名或密码错误")
		return
	}

	token, err := utils.GenerateToken(user.ID)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "签发 Token 失败")
		return
	}

	utils.OK(c, gin.H{
		"token": token,
		"user": gin.H{
			"id":         user.ID,
			"username":   user.Username,
			"avatar_url": user.AvatarURL,
		},
	})
}
