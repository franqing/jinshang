package model

import "time"

// User 平台账号，HR 与候选人同表区分 role。
type User struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Username  string    `gorm:"type:varchar(64);uniqueIndex;not null" json:"username"`
	Password  string    `gorm:"type:varchar(128);not null" json:"-"` // bcrypt
	Role      string    `gorm:"type:varchar(16);not null;index" json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (User) TableName() string { return "users" }

// CandidateProfile 候选人结构化档案，1:1 关联 users。
type CandidateProfile struct {
	UserID           int64     `gorm:"primaryKey" json:"user_id"`
	Name             string    `gorm:"type:varchar(64)" json:"name"`
	Phone            string    `gorm:"type:varchar(32);index" json:"phone"`
	Education        string    `gorm:"type:varchar(32)" json:"education"`
	School           string    `gorm:"type:varchar(128)" json:"school"`
	Experience       string    `gorm:"type:text" json:"experience"`
	Skills           string    `gorm:"type:varchar(512)" json:"skills"`
	ResumeObjectKey  string    `gorm:"type:varchar(255)" json:"resume_object_key"`
	ResumeFilename   string    `gorm:"type:varchar(255)" json:"resume_filename"`
	ResumeUploadedAt time.Time `json:"resume_uploaded_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func (CandidateProfile) TableName() string { return "candidate_profiles" }

// Job 招聘岗位，仅创建者可管理。
type Job struct {
	ID           int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	HRID         int64     `gorm:"index;not null" json:"hr_id"`
	Title        string    `gorm:"type:varchar(128);not null;index" json:"title"`
	Description  string    `gorm:"type:text" json:"description"`
	Requirements string    `gorm:"type:text" json:"requirements"`
	Salary       string    `gorm:"type:varchar(64)" json:"salary"`
	Location     string    `gorm:"type:varchar(64)" json:"location"`
	Status       string    `gorm:"type:varchar(16);not null;default:'active';index" json:"status"` // active / offline
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (Job) TableName() string { return "jobs" }

// Application 投递记录，唯一索引保证同岗位同人不重复。
type Application struct {
	ID          int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	JobID       int64     `gorm:"index:uniq_job_cand,unique;not null" json:"job_id"`
	CandidateID int64     `gorm:"index:uniq_job_cand,unique;not null" json:"candidate_id"`
	Status      string    `gorm:"type:varchar(16);not null;default:'submitted'" json:"status"`
	AppliedAt   time.Time `json:"applied_at"`
}

func (Application) TableName() string { return "applications" }

// ChatMessage HR 与 AI 的对话历史，按 HR 隔离。
type ChatMessage struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	HRID      int64     `gorm:"index;not null" json:"hr_id"`
	Role      string    `gorm:"type:varchar(16);not null" json:"role"` // user / assistant
	Content   string    `gorm:"type:text;not null" json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

func (ChatMessage) TableName() string { return "chat_messages" }
