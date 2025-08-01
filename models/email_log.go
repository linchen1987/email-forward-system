package models

import (
	"time"
)

// EmailLog 邮件处理日志表
type EmailLog struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	MessageID     string    `json:"message_id" gorm:"not null;index" comment:"Gmail消息ID"`
	Subject       string    `json:"subject" comment:"邮件主题"`
	Sender        string    `json:"sender" comment:"发件人"`
	Keyword       string    `json:"keyword" comment:"匹配的关键字"`
	TargetName    string    `json:"target_name" comment:"转发对象名称"`
	TargetEmail   string    `json:"target_email" comment:"转发目标邮箱"`
	ForwardStatus string    `json:"forward_status" gorm:"default:pending" comment:"转发状态: pending, success, failed"`
	ErrorMessage  string    `json:"error_message" comment:"错误信息"`
	ProcessedAt   time.Time `json:"processed_at" comment:"处理时间"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// TableName 指定表名
func (EmailLog) TableName() string {
	return "email_logs"
}
