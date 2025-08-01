package commands

import (
	"email-forward-system/config"
	"email-forward-system/services"
	"fmt"
	"log"
	"time"
)

// RunDaemonCommand handles the daemon command
func RunDaemonCommand() {
	fmt.Println("启动邮件转发系统后台服务...")

	// 初始化服务
	gmailService, err := services.NewGmailService(
		config.AppConfig.GmailCredentialsFile,
		config.AppConfig.GmailTokenFile,
		config.AppConfig.GmailUserEmail,
	)
	if err != nil {
		log.Printf("Gmail服务初始化失败: %v", err)
		log.Println("系统将在没有Gmail功能的情况下启动")
	}

	emailParser := services.NewEmailParser()

	forwardingService := services.NewForwardingServiceWithConfig(
		config.AppConfig.SMTPHost,
		config.AppConfig.SMTPPort,
		config.AppConfig.SMTPUsername,
		config.AppConfig.SMTPPassword,
		time.Duration(config.AppConfig.SMTPTimeout)*time.Second,
		config.AppConfig.SMTPRetryCount,
	)

	var emailProcessor *services.EmailProcessor
	if gmailService != nil {
		emailProcessor = services.NewEmailProcessor(gmailService, emailParser, forwardingService)
	}

	if emailProcessor == nil {
		log.Fatal("无法初始化邮件处理器，请检查Gmail配置")
	}

	// 启动邮件定时处理任务
	log.Printf("邮件处理定时任务已启动，间隔: %d 分钟", config.AppConfig.PullInterval)
	startEmailProcessingScheduler(emailProcessor)
}

// startEmailProcessingScheduler 启动邮件处理定时任务
func startEmailProcessingScheduler(processor *services.EmailProcessor) {
	ticker := time.NewTicker(time.Duration(config.AppConfig.PullInterval) * time.Minute)
	defer ticker.Stop()

	// 立即执行一次
	if err := processor.ProcessEmails(); err != nil {
		log.Printf("邮件处理失败: %v", err)
	}

	// 定时执行
	for {
		select {
		case <-ticker.C:
			if err := processor.ProcessEmails(); err != nil {
				log.Printf("定时邮件处理失败: %v", err)
			}
		}
	}
}
