package services

import (
	"context"
	"crypto/tls"
	"email-forward-system/models"
	"fmt"
	"log"
	"strconv"
	"time"

	"gopkg.in/gomail.v2"
)

// ForwardingService 邮件转发服务
type ForwardingService struct {
	smtpHost      string
	smtpPort      string
	smtpUsername  string
	smtpPassword  string
	timeout       time.Duration
	retryAttempts int
}

// NewForwardingService 创建邮件转发服务实例
func NewForwardingService(host, port, username, password string) *ForwardingService {
	return &ForwardingService{
		smtpHost:      host,
		smtpPort:      port,
		smtpUsername:  username,
		smtpPassword:  password,
		timeout:       30 * time.Second, // 默认30秒超时
		retryAttempts: 3,                // 默认重试3次
	}
}

// NewForwardingServiceWithConfig 创建带配置的邮件转发服务实例
func NewForwardingServiceWithConfig(host, port, username, password string, timeout time.Duration, retryAttempts int) *ForwardingService {
	return &ForwardingService{
		smtpHost:      host,
		smtpPort:      port,
		smtpUsername:  username,
		smtpPassword:  password,
		timeout:       timeout,
		retryAttempts: retryAttempts,
	}
}

// ForwardEmail 转发邮件
func (fs *ForwardingService) ForwardEmail(originalEmail *EmailMessage, target *models.ForwardTarget) error {
	// 创建邮件消息
	m := gomail.NewMessage()

	// 设置发件人
	m.SetHeader("From", fs.smtpUsername)

	// 设置收件人
	m.SetHeader("To", target.Email)

	// 设置主题，添加转发标识
	forwardSubject := fmt.Sprintf("[转发] %s", originalEmail.Subject)
	m.SetHeader("Subject", forwardSubject)

	// 构建邮件内容
	body := fs.buildForwardBody(originalEmail, target)
	m.SetBody("text/html", body)

	// 使用重试机制发送邮件
	return fs.sendEmailWithRetry(m, fmt.Sprintf("Email forwarded successfully to %s (%s)", target.Name, target.Email))
}

// buildForwardBody 构建转发邮件内容
func (fs *ForwardingService) buildForwardBody(originalEmail *EmailMessage, target *models.ForwardTarget) string {
	return fmt.Sprintf(`
<html>
<head>
    <meta charset="UTF-8">
    <title>邮件转发</title>
</head>
<body>
    <div style="font-family: Arial, sans-serif; max-width: 800px; margin: 0 auto;">
        <div style="background-color: #f8f9fa; padding: 15px; border-left: 4px solid #007bff; margin-bottom: 20px;">
            <h3 style="margin: 0; color: #007bff;">📧 邮件自动转发</h3>
            <p style="margin: 5px 0 0 0; color: #666;">此邮件由系统自动转发给您：<strong>%s</strong></p>
        </div>
        
        <div style="border: 1px solid #dee2e6; border-radius: 5px; padding: 20px; background-color: #fff;">
            <div style="border-bottom: 1px solid #dee2e6; padding-bottom: 15px; margin-bottom: 20px;">
                <table style="width: 100%%; border-collapse: collapse;">
                    <tr>
                        <td style="padding: 5px 10px; font-weight: bold; color: #495057; width: 80px;">主题:</td>
                        <td style="padding: 5px 10px; color: #212529;">%s</td>
                    </tr>
                    <tr>
                        <td style="padding: 5px 10px; font-weight: bold; color: #495057;">发件人:</td>
                        <td style="padding: 5px 10px; color: #212529;">%s</td>
                    </tr>
                    <tr>
                        <td style="padding: 5px 10px; font-weight: bold; color: #495057;">收件人:</td>
                        <td style="padding: 5px 10px; color: #212529;">%s</td>
                    </tr>
                    <tr>
                        <td style="padding: 5px 10px; font-weight: bold; color: #495057;">时间:</td>
                        <td style="padding: 5px 10px; color: #212529;">%s</td>
                    </tr>
                </table>
            </div>
            
            <div style="padding: 20px 0;">
                <h4 style="color: #495057; margin-bottom: 15px;">邮件内容:</h4>
                <div style="background-color: #f8f9fa; padding: 15px; border-radius: 3px; font-family: 'Courier New', monospace; white-space: pre-wrap; word-wrap: break-word;">%s</div>
            </div>
        </div>
        
        <div style="margin-top: 20px; padding: 15px; background-color: #f8f9fa; border-radius: 5px; text-align: center; color: #6c757d; font-size: 12px;">
            <p style="margin: 0;">本邮件由邮件转发系统自动发送 | 请勿直接回复此邮件</p>
        </div>
    </div>
</body>
</html>`,
		target.Name,
		originalEmail.Subject,
		originalEmail.From,
		originalEmail.To,
		originalEmail.Date,
		originalEmail.Body,
	)
}

// SendTestEmail 发送测试邮件
func (fs *ForwardingService) SendTestEmail(toEmail, toName string) error {
	m := gomail.NewMessage()
	m.SetHeader("From", fs.smtpUsername)
	m.SetHeader("To", toEmail)
	m.SetHeader("Subject", "邮件转发系统测试邮件")

	body := fmt.Sprintf(`
<html>
<head>
    <meta charset="UTF-8">
</head>
<body>
    <h2>邮件转发系统测试</h2>
    <p>您好 %s，</p>
    <p>这是一封测试邮件，用于验证邮件转发系统的配置是否正确。</p>
    <p>如果您收到此邮件，说明系统配置正常。</p>
    <br>
    <p>——邮件转发系统</p>
</body>
</html>`, toName)

	m.SetBody("text/html", body)

	// 使用重试机制发送邮件
	return fs.sendEmailWithRetry(m, fmt.Sprintf("Test email sent successfully to %s (%s)", toName, toEmail))
}

// sendEmailWithRetry 带重试机制的邮件发送
func (fs *ForwardingService) sendEmailWithRetry(m *gomail.Message, successMessage string) error {
	port, err := strconv.Atoi(fs.smtpPort)
	if err != nil {
		return fmt.Errorf("invalid SMTP port: %v", err)
	}

	// 创建Dialer配置
	d := gomail.NewDialer(fs.smtpHost, port, fs.smtpUsername, fs.smtpPassword)

	// 配置TLS设置
	d.TLSConfig = &tls.Config{
		ServerName:         fs.smtpHost,
		InsecureSkipVerify: false, // 建议保持安全验证
	}

	var lastErr error

	// 重试发送
	for attempt := 1; attempt <= fs.retryAttempts; attempt++ {
		log.Printf("Attempting to send email (attempt %d/%d)", attempt, fs.retryAttempts)

		// 使用 context 来控制超时
		ctx, cancel := context.WithTimeout(context.Background(), fs.timeout)

		// 创建一个 channel 来接收发送结果
		errChan := make(chan error, 1)
		go func() {
			errChan <- d.DialAndSend(m)
		}()

		// 等待发送完成或超时
		select {
		case err := <-errChan:
			cancel()
			if err == nil {
				log.Println(successMessage)
				return nil
			}
			lastErr = err
			log.Printf("Attempt %d failed: %v", attempt, err)
		case <-ctx.Done():
			cancel()
			lastErr = fmt.Errorf("email sending timeout after %v", fs.timeout)
			log.Printf("Attempt %d failed: %v", attempt, lastErr)
		}

		// 如果不是最后一次尝试，等待一段时间再重试
		if attempt < fs.retryAttempts {
			waitTime := time.Duration(attempt) * 2 * time.Second // 递增等待时间
			log.Printf("Waiting %v before retry...", waitTime)
			time.Sleep(waitTime)
		}
	}

	return fmt.Errorf("failed to send email after %d attempts, last error: %v", fs.retryAttempts, lastErr)
}

// TestConnection 测试SMTP连接
func (fs *ForwardingService) TestConnection() error {
	port, err := strconv.Atoi(fs.smtpPort)
	if err != nil {
		return fmt.Errorf("invalid SMTP port: %v", err)
	}

	d := gomail.NewDialer(fs.smtpHost, port, fs.smtpUsername, fs.smtpPassword)
	d.TLSConfig = &tls.Config{
		ServerName:         fs.smtpHost,
		InsecureSkipVerify: false,
	}

	// 使用 context 来控制连接超时
	ctx, cancel := context.WithTimeout(context.Background(), fs.timeout)
	defer cancel()

	// 创建一个 channel 来接收连接结果
	connChan := make(chan error, 1)
	go func() {
		closer, err := d.Dial()
		if err != nil {
			connChan <- err
			return
		}
		defer closer.Close()
		connChan <- nil
	}()

	// 等待连接完成或超时
	select {
	case err := <-connChan:
		if err != nil {
			return fmt.Errorf("failed to connect to SMTP server: %v", err)
		}
		log.Printf("Successfully connected to SMTP server %s:%s", fs.smtpHost, fs.smtpPort)
		return nil
	case <-ctx.Done():
		return fmt.Errorf("SMTP connection timeout after %v", fs.timeout)
	}
}
