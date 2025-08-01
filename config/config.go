package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	// 数据库配置
	DatabaseURL string

	// Gmail API 配置
	GmailCredentialsFile string
	GmailTokenFile       string
	GmailUserEmail       string

	// SMTP 配置 (用于转发邮件)
	SMTPHost       string
	SMTPPort       string
	SMTPUsername   string
	SMTPPassword   string
	SMTPTimeout    int // SMTP连接超时时间，单位：秒
	SMTPRetryCount int // SMTP重试次数

	// 邮件拉取配置
	PullInterval int // 拉取间隔，单位：分钟
}

var AppConfig *Config

func LoadConfig() {
	// 加载.env文件
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}

	AppConfig = &Config{
		DatabaseURL:          getEnv("DATABASE_URL", "root:password@tcp(localhost:3306)/email_forward?charset=utf8mb4&parseTime=True&loc=Local"),
		GmailCredentialsFile: getEnv("GMAIL_CREDENTIALS_FILE", "credentials.json"),
		GmailTokenFile:       getEnv("GMAIL_TOKEN_FILE", "token.json"),
		GmailUserEmail:       getEnv("GMAIL_USER_EMAIL", ""),
		SMTPHost:             getEnv("SMTP_HOST", "smtp.gmail.com"),
		SMTPPort:             getEnv("SMTP_PORT", "587"),
		SMTPUsername:         getEnv("SMTP_USERNAME", ""),
		SMTPPassword:         getEnv("SMTP_PASSWORD", ""),
		SMTPTimeout:          getEnvAsInt("SMTP_TIMEOUT", 30),
		SMTPRetryCount:       getEnvAsInt("SMTP_RETRY_COUNT", 3),
		PullInterval:         getEnvAsInt("PULL_INTERVAL", 5),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
