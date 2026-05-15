package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/fanguanqin/wordbook/internal/config"
)

const (
	ProviderDeepSeek = "deepseek"
	ProviderQwen     = "qwen"
)

type WordExplain struct {
	Definition string   `json:"definition"`
	Examples   []string `json:"examples"`
}

type Client struct {
	cfg    *config.Config
	client *http.Client
}

func NewClient(cfg *config.Config) *Client {
	return &Client{
		cfg: cfg,
		client: &http.Client{
			Timeout: cfg.AITimeout,
		},
	}
}

func (c *Client) ExplainWord(ctx context.Context, provider string, word string) (*WordExplain, error) {
	prompt := buildPrompt(word)
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case ProviderDeepSeek:
		if c.cfg.DeepSeekAPIKey == "" || strings.HasPrefix(c.cfg.DeepSeekAPIKey, "sk-your") {
			return nil, errors.New("未配置有效的 DEEPSEEK_API_KEY")
		}
		base := strings.TrimRight(c.cfg.DeepSeekBaseURL, "/")
		url := base + "/v1/chat/completions"
		return c.openAICompat(ctx, url, c.cfg.DeepSeekAPIKey, "deepseek-chat", prompt)
	case ProviderQwen:
		if c.cfg.DashScopeAPIKey == "" || strings.HasPrefix(c.cfg.DashScopeAPIKey, "sk-your") {
			return nil, errors.New("未配置有效的 DASHSCOPE_API_KEY")
		}
		base := strings.TrimRight(c.cfg.DashScopeBaseURL, "/")
		url := base + "/chat/completions"
		return c.openAICompat(ctx, url, c.cfg.DashScopeAPIKey, "qwen-turbo", prompt)
	default:
		return nil, fmt.Errorf("不支持的 ai_provider，仅支持 deepseek / qwen")
	}
}

func buildPrompt(word string) string {
	return fmt.Sprintf(`你是英语学习助手。请针对英文单词 %q 给出精准中文释义（可含词性），并给出恰好 3 条地道英文例句。
严禁输出 Markdown、代码块或任何解释性文字，仅输出一个 JSON 对象，格式严格如下（字段名固定）：
{"definition":"...","examples":["例句1","例句2","例句3"]}`, word)
}

type chatReq struct {
	Model    string        `json:"model"`
	Messages []chatMessage `json:"messages"`
	Temperature float64    `json:"temperature"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResp struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func (c *Client) openAICompat(ctx context.Context, url, apiKey, model, userPrompt string) (*WordExplain, error) {
	body := chatReq{
		Model: model,
		Messages: []chatMessage{
			{Role: "user", Content: userPrompt},
		},
		Temperature: 0.2,
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	res, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("调用 AI 接口失败: %w", err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, fmt.Errorf("AI 接口 HTTP %d: %s", res.StatusCode, string(b))
	}
	var cr chatResp
	if err := json.Unmarshal(b, &cr); err != nil {
		return nil, fmt.Errorf("解析 AI 响应失败: %w", err)
	}
	if cr.Error != nil && cr.Error.Message != "" {
		return nil, fmt.Errorf("AI 错误: %s", cr.Error.Message)
	}
	if len(cr.Choices) == 0 || cr.Choices[0].Message.Content == "" {
		return nil, errors.New("AI 返回内容为空")
	}
	content := stripMarkdownFence(cr.Choices[0].Message.Content)
	var out WordExplain
	if err := json.Unmarshal([]byte(content), &out); err != nil {
		return nil, fmt.Errorf("AI JSON 解析失败: %w", err)
	}
	if strings.TrimSpace(out.Definition) == "" || len(out.Examples) != 3 {
		return nil, errors.New("AI 返回格式不正确：需要 definition 与长度为 3 的 examples")
	}
	for _, ex := range out.Examples {
		if strings.TrimSpace(ex) == "" {
			return nil, errors.New("AI 返回的例句不能为空")
		}
	}
	return &out, nil
}

func stripMarkdownFence(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```JSON")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSpace(s)
	if idx := strings.LastIndex(s, "```"); idx >= 0 {
		s = strings.TrimSpace(s[:idx])
	}
	return strings.TrimSpace(s)
}
