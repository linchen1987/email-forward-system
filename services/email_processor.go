package services

import (
	"email-forward-system/database"
	"email-forward-system/models"
	"log"
	"time"
)

// EmailProcessor 邮件处理器
type EmailProcessor struct {
	gmailService      *GmailService
	parser            *EmailParser
	forwardingService *ForwardingService
}

// NewEmailProcessor 创建邮件处理器实例
func NewEmailProcessor(gmailService *GmailService, parser *EmailParser, forwardingService *ForwardingService) *EmailProcessor {
	return &EmailProcessor{
		gmailService:      gmailService,
		parser:            parser,
		forwardingService: forwardingService,
	}
}

// ProcessEmails 处理邮件
func (ep *EmailProcessor) ProcessEmails() error {
	log.Println("开始处理邮件...")

	// 获取最近的未读邮件
	emails, err := ep.gmailService.GetRecentEmails(50)
	if err != nil {
		return err
	}

	if len(emails) == 0 {
		log.Println("没有新邮件需要处理")
		return nil
	}

	log.Printf("获取到 %d 封新邮件", len(emails))

	// 处理每封邮件
	for _, email := range emails {
		if err := ep.processEmail(email); err != nil {
			log.Printf("处理邮件 %s 时出错: %v", email.ID, err)
		}
	}

	return nil
}

// processEmail 处理单封邮件
func (ep *EmailProcessor) processEmail(email *EmailMessage) error {
	db := database.GetDB()

	// 检查是否已经处理过这封邮件
	var existingLog models.EmailLog
	if err := db.Where("message_id = ?", email.ID).First(&existingLog).Error; err == nil {
		log.Printf("邮件 %s 已经处理过，跳过", email.ID)
		return nil
	}

	// 解析邮件主题
	parseResult := ep.parser.ParseSubject(email.Subject)

	// 创建邮件日志记录
	emailLog := models.EmailLog{
		MessageID:     email.ID,
		Subject:       email.Subject,
		Sender:        email.From,
		ProcessedAt:   time.Now(),
		ForwardStatus: "pending",
	}

	if !parseResult.IsValid {
		// 主题格式不正确，记录但不转发
		emailLog.ForwardStatus = "skipped"
		emailLog.ErrorMessage = "邮件主题格式不符合转发规则"

		if err := db.Create(&emailLog).Error; err != nil {
			log.Printf("保存邮件日志失败: %v", err)
		}

		// 标记邮件为已读
		ep.gmailService.MarkAsRead(email.ID)
		return nil
	}

	emailLog.Keyword = parseResult.Keyword
	emailLog.TargetName = parseResult.TargetName

	// 查找转发目标
	var target models.ForwardTarget
	err := db.Where("name = ? AND active = ?", parseResult.TargetName, true).First(&target).Error
	if err != nil {
		emailLog.ForwardStatus = "failed"
		emailLog.ErrorMessage = "未找到匹配的转发对象或对象已禁用"

		if err := db.Create(&emailLog).Error; err != nil {
			log.Printf("保存邮件日志失败: %v", err)
		}

		// 标记邮件为已读
		ep.gmailService.MarkAsRead(email.ID)
		return nil
	}

	emailLog.TargetEmail = target.Email

	// 检查关键字是否匹配（可选的额外验证）
	if target.Keywords != "" && !ep.parser.IsKeywordMatch(parseResult.Keyword, target.Keywords) {
		emailLog.ForwardStatus = "failed"
		emailLog.ErrorMessage = "关键字不匹配转发对象的关键字设置"

		if err := db.Create(&emailLog).Error; err != nil {
			log.Printf("保存邮件日志失败: %v", err)
		}

		// 标记邮件为已读
		ep.gmailService.MarkAsRead(email.ID)
		return nil
	}

	// 转发邮件
	if err := ep.forwardingService.ForwardEmail(email, &target); err != nil {
		emailLog.ForwardStatus = "failed"
		emailLog.ErrorMessage = err.Error()

		if err := db.Create(&emailLog).Error; err != nil {
			log.Printf("保存邮件日志失败: %v", err)
		}

		return err
	}

	// 转发成功
	emailLog.ForwardStatus = "success"

	if err := db.Create(&emailLog).Error; err != nil {
		log.Printf("保存邮件日志失败: %v", err)
	}

	// 标记邮件为已读
	if err := ep.gmailService.MarkAsRead(email.ID); err != nil {
		log.Printf("标记邮件为已读失败: %v", err)
	}

	log.Printf("邮件转发成功: %s -> %s (%s)", parseResult.Keyword, target.Name, target.Email)
	return nil
}
