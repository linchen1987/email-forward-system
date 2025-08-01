package services

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"strings"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/gmail/v1"
	"google.golang.org/api/option"
)

type GmailService struct {
	service *gmail.Service
	userID  string
}

// NewGmailService 创建Gmail服务实例
func NewGmailService(credentialsFile, tokenFile, userEmail string) (*GmailService, error) {
	ctx := context.Background()

	// 读取凭据文件
	b, err := ioutil.ReadFile(credentialsFile)
	if err != nil {
		return nil, fmt.Errorf("unable to read client secret file: %v", err)
	}

	// 配置OAuth2
	config, err := google.ConfigFromJSON(b, gmail.GmailModifyScope)
	if err != nil {
		return nil, fmt.Errorf("unable to parse client secret file to config: %v", err)
	}

	// 获取令牌
	client, err := getClient(config, tokenFile)
	if err != nil {
		return nil, err
	}

	// 创建Gmail服务
	srv, err := gmail.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("unable to retrieve Gmail client: %v", err)
	}

	return &GmailService{
		service: srv,
		userID:  "me", // 使用'me'表示当前认证用户
	}, nil
}

// getClient 获取OAuth2客户端
func getClient(config *oauth2.Config, tokFile string) (*http.Client, error) {
	tok, err := tokenFromFile(tokFile)
	if err != nil {
		tok = getTokenFromWeb(config)
		saveToken(tokFile, tok)
	}
	return config.Client(context.Background(), tok), nil
}

// getTokenFromWeb 从Web获取令牌
func getTokenFromWeb(config *oauth2.Config) *oauth2.Token {
	authURL := config.AuthCodeURL("state-token", oauth2.AccessTypeOffline)
	fmt.Printf("请在浏览器中打开以下链接进行授权: \n%v\n\n", authURL)
	fmt.Println("授权完成后，浏览器会跳转到一个无法访问的页面，这是正常的！")
	fmt.Println("请从地址栏复制完整的URL，然后从中提取授权码。")
	fmt.Println("URL格式: http://localhost/?state=state-token&code=授权码")
	fmt.Println("您只需要复制 'code=' 后面的部分（到 & 符号前或URL结尾）")
	fmt.Print("\n请输入授权码: ")

	var authCode string
	if _, err := fmt.Scan(&authCode); err != nil {
		log.Fatalf("Unable to read authorization code: %v", err)
	}

	tok, err := config.Exchange(context.TODO(), authCode)
	if err != nil {
		log.Fatalf("Unable to retrieve token from web: %v", err)
	}
	return tok
}

// tokenFromFile 从文件获取令牌
func tokenFromFile(file string) (*oauth2.Token, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	tok := &oauth2.Token{}
	err = json.NewDecoder(f).Decode(tok)
	return tok, err
}

// saveToken 保存令牌到文件
func saveToken(path string, token *oauth2.Token) {
	fmt.Printf("Saving credential file to: %s\n", path)
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		log.Fatalf("Unable to cache oauth token: %v", err)
	}
	defer f.Close()
	json.NewEncoder(f).Encode(token)
}

// GetRecentEmails 获取最近的邮件
func (gs *GmailService) GetRecentEmails(maxResults int64) ([]*EmailMessage, error) {
	// 获取邮件列表
	req := gs.service.Users.Messages.List(gs.userID).MaxResults(maxResults)

	// 只获取收件箱的邮件
	req.LabelIds("INBOX")

	// 只获取未读邮件
	req.Q("is:unread")

	r, err := req.Do()
	if err != nil {
		return nil, fmt.Errorf("unable to retrieve messages: %v", err)
	}

	var emails []*EmailMessage
	for _, m := range r.Messages {
		// 获取邮件详细信息
		msg, err := gs.service.Users.Messages.Get(gs.userID, m.Id).Do()
		if err != nil {
			log.Printf("Unable to retrieve message %s: %v", m.Id, err)
			continue
		}

		email := &EmailMessage{
			ID:       msg.Id,
			ThreadId: msg.ThreadId,
		}

		// 解析邮件头信息
		for _, header := range msg.Payload.Headers {
			switch header.Name {
			case "Subject":
				email.Subject = header.Value
			case "From":
				email.From = header.Value
			case "To":
				email.To = header.Value
			case "Date":
				email.Date = header.Value
			}
		}

		// 获取邮件正文
		email.Body = extractBody(msg.Payload)

		emails = append(emails, email)
	}

	return emails, nil
}

// EmailMessage 邮件消息结构
type EmailMessage struct {
	ID       string `json:"id"`
	ThreadId string `json:"thread_id"`
	Subject  string `json:"subject"`
	From     string `json:"from"`
	To       string `json:"to"`
	Date     string `json:"date"`
	Body     string `json:"body"`
}

// extractBody 提取邮件正文
func extractBody(payload *gmail.MessagePart) string {
	if payload.Body != nil && payload.Body.Data != "" {
		data, err := base64URLDecode(payload.Body.Data)
		if err == nil {
			return string(data)
		}
	}

	// 如果是多部分消息，递归查找
	for _, part := range payload.Parts {
		if part.MimeType == "text/plain" || part.MimeType == "text/html" {
			if part.Body != nil && part.Body.Data != "" {
				data, err := base64URLDecode(part.Body.Data)
				if err == nil {
					return string(data)
				}
			}
		}
	}

	return ""
}

// base64URLDecode 解码base64URL
func base64URLDecode(data string) ([]byte, error) {
	// Gmail API返回的是base64url编码，需要先转换为标准base64
	// 替换base64url特有字符为标准base64字符
	data = strings.ReplaceAll(data, "-", "+")
	data = strings.ReplaceAll(data, "_", "/")

	// 添加必要的填充
	switch len(data) % 4 {
	case 2:
		data += "=="
	case 3:
		data += "="
	}

	return base64.StdEncoding.DecodeString(data)
}

// MarkAsRead 标记邮件为已读
func (gs *GmailService) MarkAsRead(messageID string) error {
	modifyReq := &gmail.ModifyMessageRequest{
		RemoveLabelIds: []string{"UNREAD"},
	}

	_, err := gs.service.Users.Messages.Modify(gs.userID, messageID, modifyReq).Do()
	return err
}
