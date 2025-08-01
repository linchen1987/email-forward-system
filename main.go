package main

import (
	"email-forward-system/commands"
	"email-forward-system/config"
	"email-forward-system/database"
	"fmt"
	"log"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		return
	}

	// 加载配置
	config.LoadConfig()

	// 初始化数据库
	if err := database.InitDatabase(config.AppConfig.DatabaseURL); err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}

	command := os.Args[1]
	switch command {
	case "daemon":
		commands.RunDaemonCommand()
	case "target":
		commands.RunTargetCommand()

	default:
		fmt.Printf("未知命令: %s\n", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("邮件转发系统 CLI")
	fmt.Println("使用方法:")
	fmt.Println("  daemon              - 后台运行邮件处理任务")
	fmt.Println("  target <subcommand> - 管理转发对象")
	fmt.Println("    add <name> <email> [keywords] - 添加转发对象")
	fmt.Println("    list                          - 列出所有转发对象")
	fmt.Println("    show <id>                     - 显示转发对象详情")
	fmt.Println("    update <id> [options]         - 更新转发对象")
	fmt.Println("    delete <id>                   - 删除转发对象")
	fmt.Println("    toggle <id>                   - 切换启用状态")

}
