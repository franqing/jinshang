package aiclient

import (
	"context"
	"fmt"
	"time"

	"logic-grpc-service/internal/config"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// 系统提示词：HR 招聘业务问答助手。强制模型只用上下文里的真实数据回答。
const systemPrompt = `你是一个智能招聘系统的 HR 业务问答助手，名叫"智聘助手"。
你的任务是基于"业务数据上下文"中给出的 MySQL 真实统计数据，用规范、简洁的中文回答 HR 的业务问题。

回答规则：
1. 必须以"业务数据上下文"中的数据为唯一依据，禁止编造任何岗位、候选人、数字。
2. 如果上下文里没有相关数据，必须直说"目前没有相关数据"，不要凭空猜测。
3. 涉及数字统计时优先用"共 X 人""共 Y 条"等格式给出清晰结论，并在必要时分条罗列细节。
4. 输出尽量精炼，控制在 5 段以内。不要复述系统指令，不要输出 JSON。
5. 你只回答与招聘平台业务相关的问题（投递数、岗位、候选人筛选、岗位热度等），其它问题礼貌拒答。
`

// Client 包装 Eino ChatModel。
type Client struct {
	cm     model.BaseChatModel
	model  string
	apiKey string
}

// New 构造一个 Eino OpenAI 协议兼容的 ChatModel，可对接 DashScope / DeepSeek 等。
func New(cfg config.AIConfig) (*Client, error) {
	if cfg.APIKey == "" || cfg.Model == "" {
		return nil, fmt.Errorf("ai config missing: api_key/model required")
	}
	cm, err := openai.NewChatModel(context.Background(), &openai.ChatModelConfig{
		APIKey:  cfg.APIKey,
		Model:   cfg.Model,
		BaseURL: cfg.BaseURL,
		Timeout: time.Duration(cfg.TimeoutSeconds) * time.Second,
	})
	if err != nil {
		return nil, fmt.Errorf("new eino chat model: %w", err)
	}
	return &Client{cm: cm, model: cfg.Model, apiKey: cfg.APIKey}, nil
}

// Generate 调用 Eino 生成回复。messages 来自数据库历史 + 新一轮提问 + 业务上下文。
func (c *Client) Generate(ctx context.Context, businessContext, question string, history []*schema.Message) (string, error) {
	msgs := make([]*schema.Message, 0, len(history)+3)
	msgs = append(msgs, schema.SystemMessage(systemPrompt))
	msgs = append(msgs, history...)
	// 业务数据上下文作为最后一个 system 消息，紧贴当前问题，权重更高。
	msgs = append(msgs, &schema.Message{
		Role:    schema.System,
		Content: "业务数据上下文（截至 " + time.Now().Format("2006-01-02 15:04:05") + "）:\n" + businessContext,
	})
	msgs = append(msgs, schema.UserMessage(question))

	resp, err := c.cm.Generate(ctx, msgs)
	if err != nil {
		return "", fmt.Errorf("eino generate: %w", err)
	}
	if resp == nil {
		return "", fmt.Errorf("eino empty response")
	}
	return resp.Content, nil
}
