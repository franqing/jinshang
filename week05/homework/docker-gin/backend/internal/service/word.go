package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/fanguanqin/wordbook/internal/model"
	"github.com/fanguanqin/wordbook/internal/pkg/wordsutil"
	"github.com/fanguanqin/wordbook/internal/service/ai"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

var locShanghai *time.Location

func init() {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		loc = time.FixedZone("CST", 8*3600)
	}
	locShanghai = loc
}

type WordService struct {
	db *gorm.DB
	ac *ai.Client
}

func NewWordService(db *gorm.DB, ac *ai.Client) *WordService {
	return &WordService{db: db, ac: ac}
}

type WordPayload struct {
	Word        string   `json:"word"`
	Definition  string   `json:"definition"`
	Examples    []string `json:"examples"`
	AiProvider  string   `json:"ai_provider"`
	Source      string   `json:"source,omitempty"`
}

func (s *WordService) Query(userID uint64, rawWord string, aiProvider string) (*WordPayload, error) {
	norm := wordsutil.NormalizeWord(rawWord)
	if norm == "" {
		return nil, errors.New("单词不能为空")
	}

	var uw model.UserWord
	err := s.db.Where("user_id = ? AND word = ?", userID, norm).First(&uw).Error
	if err == nil {
		var ex []string
		_ = json.Unmarshal(uw.Examples, &ex)
		return &WordPayload{
			Word:       uw.Word,
			Definition: uw.Definition,
			Examples:   ex,
			AiProvider: uw.AiProvider,
			Source:     "database",
		}, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	out, err := s.ac.ExplainWord(context.Background(), aiProvider, norm)
	if err != nil {
		return nil, err
	}
	return &WordPayload{
		Word:       norm,
		Definition: out.Definition,
		Examples:   out.Examples,
		AiProvider: strings.ToLower(strings.TrimSpace(aiProvider)),
		Source:     "ai",
	}, nil
}

func (s *WordService) Save(userID uint64, p *WordPayload) (*model.UserWord, error) {
	norm := wordsutil.NormalizeWord(p.Word)
	if norm == "" {
		return nil, errors.New("单词不能为空")
	}
	if strings.TrimSpace(p.Definition) == "" || len(p.Examples) != 3 {
		return nil, errors.New("释义与例句格式不正确（需要 3 条例句）")
	}
	prov := strings.ToLower(strings.TrimSpace(p.AiProvider))
	if prov != ai.ProviderDeepSeek && prov != ai.ProviderQwen {
		return nil, errors.New("ai_provider 仅支持 deepseek / qwen")
	}

	exJSON, err := json.Marshal(p.Examples)
	if err != nil {
		return nil, err
	}

	var existing model.UserWord
	q := s.db.Unscoped().Where("user_id = ? AND word = ?", userID, norm).First(&existing)
	if q.Error == nil {
		if existing.DeletedAt.Valid {
			if err := s.db.Unscoped().Model(&model.UserWord{}).Where("id = ?", existing.ID).Updates(map[string]interface{}{
				"definition":  p.Definition,
				"examples":    datatypes.JSON(exJSON),
				"ai_provider": prov,
				"deleted_at":  nil,
			}).Error; err != nil {
				return nil, err
			}
			existing.Definition = p.Definition
			existing.Examples = datatypes.JSON(exJSON)
			existing.AiProvider = prov
			return &existing, nil
		}
		return nil, errors.New("该单词已在单词本中")
	}
	if !errors.Is(q.Error, gorm.ErrRecordNotFound) {
		return nil, q.Error
	}

	uw := &model.UserWord{
		UserID:     userID,
		Word:       norm,
		Definition: p.Definition,
		Examples:   datatypes.JSON(exJSON),
		AiProvider: prov,
	}
	if err := s.db.Create(uw).Error; err != nil {
		return nil, err
	}
	return uw, nil
}

type WordListResult struct {
	Total int64          `json:"total"`
	List  []WordListItem `json:"list"`
}

type WordListItem struct {
	ID          uint64   `json:"id"`
	Word        string   `json:"word"`
	Definition  string   `json:"definition"`
	Examples    []string `json:"examples"`
	AiProvider  string   `json:"ai_provider"`
	CreatedAt   string   `json:"created_at"`
}

func (s *WordService) List(userID uint64, page, pageSize int) (*WordListResult, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 5
	}
	var total int64
	if err := s.db.Model(&model.UserWord{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, err
	}
	var rows []model.UserWord
	offset := (page - 1) * pageSize
	if err := s.db.Where("user_id = ?", userID).
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]WordListItem, 0, len(rows))
	for _, r := range rows {
		var ex []string
		_ = json.Unmarshal(r.Examples, &ex)
		out = append(out, WordListItem{
			ID:         r.ID,
			Word:       r.Word,
			Definition: r.Definition,
			Examples:   ex,
			AiProvider: r.AiProvider,
			CreatedAt:  r.CreatedAt.In(locShanghai).Format("2006-01-02 15:04:05"),
		})
	}
	return &WordListResult{Total: total, List: out}, nil
}

func (s *WordService) SoftDelete(userID uint64, id uint64) error {
	res := s.db.Where("user_id = ? AND id = ?", userID, id).Delete(&model.UserWord{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
