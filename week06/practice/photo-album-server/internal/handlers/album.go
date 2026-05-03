package handlers

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"phone-album-server/internal/database"
	"phone-album-server/internal/middleware"
	"phone-album-server/internal/models"
	"phone-album-server/internal/utils"
)

type createAlbumReq struct {
	Name        string `json:"name"        binding:"required,min=1,max=128"`
	Description string `json:"description" binding:"max=512"`
	IsPublic    bool   `json:"is_public"`
}

// 创建相册 POST /api/v1/albums (application/json)
//
// UserID 必须从 JWT 上下文取得，绝不信任客户端传入字段
func CreateAlbum(c *gin.Context) {
	var req createAlbumReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, http.StatusBadRequest, "请求体格式错误: "+err.Error())
		return
	}

	uid := middleware.CurrentUserID(c)
	album := models.Album{
		UserID:      uid,
		Name:        strings.TrimSpace(req.Name),
		Description: strings.TrimSpace(req.Description),
		IsPublic:    req.IsPublic,
	}
	if err := database.DB().Create(&album).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "创建相册失败: "+err.Error())
		return
	}

	utils.OK(c, album)
}

// 我的相册列表 GET /api/v1/albums?page=1&page_size=10
//
// 严格 WHERE user_id = current_user，只返回当前用户的相册
func ListMyAlbums(c *gin.Context) {
	uid := middleware.CurrentUserID(c)
	page := utils.ParsePagination(c)

	var (
		total int64
		list  []models.Album
	)
	db := database.DB().Model(&models.Album{}).Where("user_id = ?", uid)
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

// 用于公开广场返回的扁平结构，嵌套 creator 信息
type publicAlbumDTO struct {
	ID          uint        `json:"id"`
	Name        string      `json:"name"`
	Description string      `json:"description"`
	IsPublic    bool        `json:"is_public"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
	Creator     creatorInfo `json:"creator"`
}

type creatorInfo struct {
	ID        uint   `json:"id"`
	Username  string `json:"username"`
	AvatarURL string `json:"avatar_url"`
}

// 公开广场 GET /api/v1/albums/public?page=1&page_size=10
//
// WHERE is_public = true，使用 Preload("User") 联表，
// 响应中嵌入 creator: { username, avatar_url } 供前端展示
func ListPublicAlbums(c *gin.Context) {
	page := utils.ParsePagination(c)

	var (
		total  int64
		albums []models.Album
	)
	db := database.DB().Model(&models.Album{}).Where("is_public = ?", true)
	if err := db.Count(&total).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "查询失败: "+err.Error())
		return
	}
	if err := db.Preload("User").
		Order("created_at DESC").
		Offset(page.Offset()).Limit(page.Limit()).
		Find(&albums).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "查询失败: "+err.Error())
		return
	}

	dto := make([]publicAlbumDTO, 0, len(albums))
	for _, a := range albums {
		dto = append(dto, publicAlbumDTO{
			ID:          a.ID,
			Name:        a.Name,
			Description: a.Description,
			IsPublic:    a.IsPublic,
			CreatedAt:   a.CreatedAt,
			UpdatedAt:   a.UpdatedAt,
			Creator: creatorInfo{
				ID:        a.User.ID,
				Username:  a.User.Username,
				AvatarURL: a.User.AvatarURL,
			},
		})
	}

	utils.OK(c, utils.PageResult{
		Total:    total,
		Page:     page.Page,
		PageSize: page.PageSize,
		List:     dto,
	})
}
