# Gmail API 设置指南

## 获取 Gmail credentials.json

1. 创建/选择项目: 访问 [Google Cloud Console](https://console.cloud.google.com/)
2. 启用 Gmail API: 在左侧菜单中选择 "API 和服务" > "库", 搜索 "Gmail API" 并启用
3. 确保 OAuth 已配置
4. 创建 OAuth 2.0 凭据
5. 下载凭据文件，将文件放在项目根目录下 `credentials.json`

## 首次认证

1. 配置环境变量
```bash
cp env.example .env
```

编辑 `.env` 文件：
```env
GMAIL_CREDENTIALS_FILE=credentials.json
GMAIL_TOKEN_FILE=token.json
GMAIL_USER_EMAIL=your-gmail@gmail.com
```

2. 首次运行程序 `go run main.go`
3. 根据提示完成认证
4. 认证成功后，项目根目录会自动生成 `token.json` 文件

### 重新认证
如需重新认证：
```bash
rm token.json
go run main.go
```

## SMTP 配置

### Gmail SMTP 配置
1. 启用两步验证: `https://myaccount.google.com/security`
2. 生成应用密码: `https://myaccount.google.com/apppasswords`
3. **更新 .env 配置**
```env
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USERNAME=your-gmail@gmail.com
SMTP_PASSWORD=your-app-password  # 使用应用密码，不是账户密码
```