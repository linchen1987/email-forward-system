# 邮件拉取与主题转发程序

一个基于 Golang + GORM + MySQL 的智能邮件转发程序，能够自动拉取 Gmail 邮箱中的邮件，根据邮件主题中的关键字和转发对象名称进行智能匹配和转发。

## 项目介绍
- 本项目使用 AI + 人工实现
- 用时：约 3 小时
- 本项目为试题，只实现了核心功能。
    - 程序通过 CLI 交互
    - 使用轮询机制机动拉取 GMAIL 最近的未读邮件
    - 使用 CLI 配置转发对象和关键词（关键词可配置多个）
    - 如命中 (标题格式为 `关键词 - 转发对象` )，自动转发至配置的邮箱
    - 转发通过重试机制增加可靠性
- 真实场景中可以继续完善：
    - 改进健壮性和可靠性，处理更多边界 case
    - 支持容器化部署
    - 实现日志记录和统计
    - 支持自动化测试
    - 实现 Web API

## ✨ 功能特性

- 📧 **自动转发**: 自动转发邮件到指定目标邮箱
- 👥 **转发对象管理**

## 🏗️ 技术架构

- **数据库**: MySQL 8.0
- **ORM**: GORM (Go对象关系映射)
- **邮件服务**: Gmail API + SMTP

## 📋 系统要求

- Go 1.21+
- MySQL 8.0+

## 🚀 快速开始

1. 克隆项目

```bash
git clone <repository-url>
cd email-forward-system
cp env.example .env
```

2. 安装依赖
```bash
go mod tidy
```
3. Gmail API 设置
    参考 [SETUP.md](./SETUP.md)
4. 设置数据库
在 `.env` 中设置 `DATABASE_URL`
5. 配置转发对象
```bash
go run main.go target add "客服团队" "xxx@email.com" "关键字1,关键字2"
```
6. 运行应用
```bash
go run main.go daemon
```