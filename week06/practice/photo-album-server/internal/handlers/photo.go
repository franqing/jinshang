package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"phone-album-server/internal/config"
	"phone-album-server/internal/database"
	"phone-album-server/internal/middleware"
	"phone-album-server/internal/models"
	"phone-album-server/internal/utils"
)

func parseAlbumID(c *gin.Context) (uint, bool) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id == 0 {
		utils.Fail(c, http.StatusBadRequest, "相册 id 不合法")
		return 0, false
	}
	return uint(id), true
}

// 上传照片 POST /api/v1/albums/:id/photos (multipart/form-data)
//
// 表单字段:
//   - photo (必填，图片文件)
//
// 核心权限点:
//   - 当前用户必须是该相册的创建者，否则 403
//
// 文件落盘:
//   - 按相册 ID 分目录: uploads/photos/<album_id>/<uuid>.ext
//   - 同样做扩展名 + MIME + 大小（≤ 10MB）三重校验
func UploadPhoto(c *gin.Context) {
	albumID, ok := parseAlbumID(c)
	if !ok {
		return
	}
	uid := middleware.CurrentUserID(c)

	var album models.Album
	err := database.DB().First(&album, albumID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		utils.Fail(c, http.StatusNotFound, "相册不存在")
		return
	}
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "查询相册失败")
		return
	}
	if album.UserID != uid {
		utils.Fail(c, http.StatusForbidden, "无权向该相册上传照片")
		return
	}

	cfg := config.Get()
	fh, err := c.FormFile("photo")
	if err != nil {
		utils.Fail(c, http.StatusBadRequest, "缺少照片文件 photo")
		return
	}
	ext, err := utils.ValidateImage(fh, cfg.PhotoMaxSize)
	if err != nil {
		utils.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	dir := filepath.Join(cfg.UploadDir, "photos", fmt.Sprintf("%d", albumID))
	fileName, err := utils.SaveUploadFile(fh, dir, ext)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	relPath := "/" + strings.ReplaceAll(filepath.ToSlash(filepath.Join(cfg.UploadDir, "photos", fmt.Sprintf("%d", albumID), fileName)), "\\", "/")

	photo := models.Photo{
		AlbumID:      albumID,
		UserID:       uid,
		FilePath:     relPath,
		OriginalName: fh.Filename,
		Size:         fh.Size,
	}
	if err := database.DB().Create(&photo).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "保存照片记录失败: "+err.Error())
		return
	}

	utils.OK(c, photo)
}

// 查看相册内照片 GET /api/v1/albums/:id/photos?page=1&page_size=10
//
// 越权访问拦截:
//   - 相册不存在 -> 404
//   - is_public=false 且 album.user_id != current_user -> 403
//   - 其余按 created_at DESC 分页返回
func ListPhotos(c *gin.Context) {
	albumID, ok := parseAlbumID(c)
	if !ok {
		return
	}
	uid := middleware.CurrentUserID(c)

	var album models.Album
	err := database.DB().First(&album, albumID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		utils.Fail(c, http.StatusNotFound, "相册不存在")
		return
	}
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "查询相册失败")
		return
	}
	if !album.IsPublic && album.UserID != uid {
		utils.Fail(c, http.StatusForbidden, "无权访问该私有相册")
		return
	}

	page := utils.ParsePagination(c)

	var (
		total int64
		list  []models.Photo
	)
	db := database.DB().Model(&models.Photo{}).Where("album_id = ?", albumID)
	if err := db.Count(&total).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "查询失败: "+err.Error())
		return
	}
	if err := db.Order("created_at DESC").
		Offset(page.Offset()).Limit(page.Limit()).
		Find(&list).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "查询失败: "+err.Error())
		return
	}

	utils.OK(c, utils.PageResult{
		Total:    total,
		Page:     page.Page,
		PageSize: page.PageSize,
		List:     list,
	})
}
