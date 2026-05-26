package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"logic-grpc-service/internal/aiclient"
	"logic-grpc-service/internal/dao"
	"logic-grpc-service/internal/model"
	pb "logic-grpc-service/pkg/pb"

	"github.com/cloudwego/eino/schema"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ChatService struct {
	pb.UnimplementedChatServiceServer
	D  *dao.DAO
	AI *aiclient.Client
}

func NewChatService(d *dao.DAO, a *aiclient.Client) *ChatService { return &ChatService{D: d, AI: a} }

// Chat 整合：解析意图 → 查 MySQL 真实数据 → 拼业务上下文 → Eino → 持久化
func (s *ChatService) Chat(ctx context.Context, req *pb.ChatRequest) (*pb.ChatResponse, error) {
	if err := assertHR(s.D, req.GetHrId()); err != nil {
		return nil, err
	}
	question := strings.TrimSpace(req.GetQuestion())
	if question == "" {
		return nil, status.Error(codes.InvalidArgument, "提问内容不能为空")
	}
	if len([]rune(question)) > 500 {
		return nil, status.Error(codes.InvalidArgument, "提问长度不能超过 500 字")
	}

	bizCtx := s.buildBusinessContext(req.GetHrId(), question)

	// 加载历史（最近 10 轮），转 schema 消息给 Eino
	var history []model.ChatMessage
	if err := s.D.DB.Where("hr_id = ?", req.GetHrId()).
		Order("id DESC").Limit(20).Find(&history).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	// 翻转为时间正序
	for i, j := 0, len(history)-1; i < j; i, j = i+1, j-1 {
		history[i], history[j] = history[j], history[i]
	}
	einoHistory := make([]*schema.Message, 0, len(history))
	for _, h := range history {
		switch h.Role {
		case "user":
			einoHistory = append(einoHistory, schema.UserMessage(h.Content))
		case "assistant":
			einoHistory = append(einoHistory, schema.AssistantMessage(h.Content, nil))
		}
	}

	answer, err := s.AI.Generate(ctx, bizCtx, question, einoHistory)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "AI 调用失败: %v", err)
	}

	now := time.Now()
	userMsg := model.ChatMessage{HRID: req.GetHrId(), Role: "user", Content: question, CreatedAt: now}
	if err := s.D.DB.Create(&userMsg).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	asstMsg := model.ChatMessage{HRID: req.GetHrId(), Role: "assistant", Content: answer, CreatedAt: time.Now()}
	if err := s.D.DB.Create(&asstMsg).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}

	return &pb.ChatResponse{
		UserMessage:      toChatMsgPB(&userMsg),
		AssistantMessage: toChatMsgPB(&asstMsg),
	}, nil
}

func (s *ChatService) History(ctx context.Context, req *pb.ChatHistoryRequest) (*pb.ChatHistoryResponse, error) {
	if err := assertHR(s.D, req.GetHrId()); err != nil {
		return nil, err
	}
	limit := int(req.GetLimit())
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	var msgs []model.ChatMessage
	if err := s.D.DB.Where("hr_id = ?", req.GetHrId()).
		Order("id DESC").Limit(limit).Find(&msgs).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	// 倒序拿到后翻为时间正序
	for i, j := 0, len(msgs)-1; i < j; i, j = i+1, j-1 {
		msgs[i], msgs[j] = msgs[j], msgs[i]
	}
	resp := &pb.ChatHistoryResponse{}
	for i := range msgs {
		resp.Messages = append(resp.Messages, toChatMsgPB(&msgs[i]))
	}
	return resp, nil
}

func toChatMsgPB(m *model.ChatMessage) *pb.ChatMessage {
	return &pb.ChatMessage{
		Id:        m.ID,
		HrId:      m.HRID,
		Role:      m.Role,
		Content:   m.Content,
		CreatedAt: m.CreatedAt.Unix(),
	}
}

// buildBusinessContext 是 AI 业务问答固定流程的"解析意图 + 查 MySQL"环节。
// 简化版：抽取 HR 自己关心的全平台 + 个人岗位 + 投递数等关键指标，按 Markdown 表格交给模型。
func (s *ChatService) buildBusinessContext(hrID int64, question string) string {
	var b strings.Builder
	b.WriteString("【全平台总览】\n")
	var totalJobs, activeJobs, totalCandidates, totalApps int64
	s.D.DB.Model(&model.Job{}).Count(&totalJobs)
	s.D.DB.Model(&model.Job{}).Where("status = ?", "active").Count(&activeJobs)
	s.D.DB.Model(&model.User{}).Where("role = ?", "candidate").Count(&totalCandidates)
	s.D.DB.Model(&model.Application{}).Count(&totalApps)
	fmt.Fprintf(&b, "- 平台岗位总数: %d（其中在招 %d）\n", totalJobs, activeJobs)
	fmt.Fprintf(&b, "- 注册候选人总数: %d\n", totalCandidates)
	fmt.Fprintf(&b, "- 平台累计投递记录: %d\n", totalApps)

	// 个人岗位 + 投递明细
	var myJobs []model.Job
	s.D.DB.Where("hr_id = ?", hrID).Order("id DESC").Find(&myJobs)
	fmt.Fprintf(&b, "\n【你（HR ID=%d）发布的岗位明细】(共 %d 个)\n", hrID, len(myJobs))
	jobIDs := make([]int64, 0, len(myJobs))
	for _, j := range myJobs {
		jobIDs = append(jobIDs, j.ID)
		var cnt int64
		s.D.DB.Model(&model.Application{}).Where("job_id = ?", j.ID).Count(&cnt)
		fmt.Fprintf(&b, "- 岗位ID=%d《%s》状态=%s 城市=%s 薪资=%s 投递人数=%d\n",
			j.ID, j.Title, j.Status, safe(j.Location), safe(j.Salary), cnt)
	}

	// Top 5 热度岗位
	type hot struct {
		JobID int64
		Title string
		Cnt   int64
	}
	var hots []hot
	s.D.DB.Raw(`SELECT j.id AS job_id, j.title AS title, COUNT(a.id) AS cnt
		FROM jobs j LEFT JOIN applications a ON a.job_id = j.id
		WHERE j.hr_id = ?
		GROUP BY j.id, j.title
		ORDER BY cnt DESC
		LIMIT 5`, hrID).Scan(&hots)
	if len(hots) > 0 {
		b.WriteString("\n【你的岗位热度 Top5】\n")
		for i, h := range hots {
			fmt.Fprintf(&b, "%d. 岗位ID=%d《%s》投递 %d 人\n", i+1, h.JobID, h.Title, h.Cnt)
		}
	}

	// 你的候选人投递快照（最多 30 条，包含档案，供 AI 做筛选回答）
	if len(jobIDs) > 0 {
		type row struct {
			JobID     int64
			JobTitle  string
			Name      string
			Phone     string
			Education string
			School    string
			Skills    string
			AppliedAt time.Time
		}
		var rows []row
		s.D.DB.Raw(`SELECT a.job_id, j.title AS job_title,
			p.name, p.phone, p.education, p.school, p.skills, a.applied_at
			FROM applications a
			JOIN jobs j ON j.id = a.job_id
			LEFT JOIN candidate_profiles p ON p.user_id = a.candidate_id
			WHERE a.job_id IN ?
			ORDER BY a.id DESC
			LIMIT 30`, jobIDs).Scan(&rows)
		if len(rows) > 0 {
			fmt.Fprintf(&b, "\n【近期投递候选人快照】(最多 30 条)\n")
			b.WriteString("| 岗位 | 候选人 | 学历 | 院校 | 技能 | 投递时间 |\n")
			b.WriteString("|---|---|---|---|---|---|\n")
			for _, r := range rows {
				fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s |\n",
					r.JobTitle, safe(r.Name), safe(r.Education), safe(r.School),
					safe(r.Skills), r.AppliedAt.Format("2006-01-02 15:04"))
			}
		}
	}

	return b.String()
}

func safe(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
