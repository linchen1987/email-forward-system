package commands

import (
	"email-forward-system/database"
	"email-forward-system/models"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// RunTargetCommand handles all target-related subcommands
func RunTargetCommand() {
	if len(os.Args) < 3 {
		fmt.Println("target 子命令需要指定操作")
		fmt.Println("使用方法: target <add|list|show|update|delete|toggle> [args...]")
		return
	}

	subCmd := os.Args[2]
	switch subCmd {
	case "add":
		addTarget()
	case "list":
		listTargets()
	case "show":
		showTarget()
	case "update":
		updateTarget()
	case "delete":
		deleteTarget()
	case "toggle":
		toggleTarget()
	default:
		fmt.Printf("未知的 target 子命令: %s\n", subCmd)
	}
}

func addTarget() {
	if len(os.Args) < 5 {
		fmt.Println("使用方法: target add <name> <email> [keywords]")
		return
	}

	name := os.Args[3]
	email := os.Args[4]
	keywords := ""
	if len(os.Args) > 5 {
		keywords = strings.Join(os.Args[5:], " ")
	}

	target := models.ForwardTarget{
		Name:     name,
		Email:    email,
		Keywords: keywords,
		Active:   true,
	}

	db := database.GetDB()
	if err := db.Create(&target).Error; err != nil {
		fmt.Printf("添加转发对象失败: %v\n", err)
		return
	}

	fmt.Printf("转发对象添加成功 [ID: %d]\n", target.ID)
	fmt.Printf("名称: %s\n", target.Name)
	fmt.Printf("邮箱: %s\n", target.Email)
	fmt.Printf("关键字: %s\n", target.Keywords)
}

func listTargets() {
	db := database.GetDB()
	var targets []models.ForwardTarget
	if err := db.Find(&targets).Error; err != nil {
		fmt.Printf("获取转发对象列表失败: %v\n", err)
		return
	}

	if len(targets) == 0 {
		fmt.Println("暂无转发对象")
		return
	}

	fmt.Printf("%-4s %-20s %-30s %-20s %-8s\n", "ID", "名称", "邮箱", "关键字", "状态")
	fmt.Println(strings.Repeat("-", 85))
	for _, target := range targets {
		status := "禁用"
		if target.Active {
			status = "启用"
		}
		keywords := target.Keywords
		if len(keywords) > 18 {
			keywords = keywords[:15] + "..."
		}
		fmt.Printf("%-4d %-20s %-30s %-20s %-8s\n",
			target.ID, target.Name, target.Email, keywords, status)
	}
}

func showTarget() {
	if len(os.Args) < 4 {
		fmt.Println("使用方法: target show <id>")
		return
	}

	id, err := strconv.Atoi(os.Args[3])
	if err != nil {
		fmt.Printf("无效的ID: %s\n", os.Args[3])
		return
	}

	db := database.GetDB()
	var target models.ForwardTarget
	if err := db.First(&target, id).Error; err != nil {
		fmt.Printf("转发对象不存在: %v\n", err)
		return
	}

	status := "禁用"
	if target.Active {
		status = "启用"
	}

	fmt.Printf("ID: %d\n", target.ID)
	fmt.Printf("名称: %s\n", target.Name)
	fmt.Printf("邮箱: %s\n", target.Email)
	fmt.Printf("关键字: %s\n", target.Keywords)
	fmt.Printf("状态: %s\n", status)
	fmt.Printf("创建时间: %s\n", target.CreatedAt.Format("2006-01-02 15:04:05"))
	fmt.Printf("更新时间: %s\n", target.UpdatedAt.Format("2006-01-02 15:04:05"))
}

func updateTarget() {
	if len(os.Args) < 4 {
		fmt.Println("使用方法: target update <id> [-name <name>] [-email <email>] [-keywords <keywords>] [-active <true|false>]")
		return
	}

	id, err := strconv.Atoi(os.Args[3])
	if err != nil {
		fmt.Printf("无效的ID: %s\n", os.Args[3])
		return
	}

	// 解析更新参数
	args := os.Args[4:]
	updates := make(map[string]interface{})

	for i := 0; i < len(args); i += 2 {
		if i+1 >= len(args) {
			break
		}

		switch args[i] {
		case "-name":
			updates["name"] = args[i+1]
		case "-email":
			updates["email"] = args[i+1]
		case "-keywords":
			updates["keywords"] = args[i+1]
		case "-active":
			if args[i+1] == "true" {
				updates["active"] = true
			} else if args[i+1] == "false" {
				updates["active"] = false
			}
		}
	}

	if len(updates) == 0 {
		fmt.Println("没有指定要更新的字段")
		return
	}

	db := database.GetDB()
	if err := db.Model(&models.ForwardTarget{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		fmt.Printf("更新转发对象失败: %v\n", err)
		return
	}

	fmt.Printf("转发对象 [ID: %d] 更新成功\n", id)
}

func deleteTarget() {
	if len(os.Args) < 4 {
		fmt.Println("使用方法: target delete <id>")
		return
	}

	id, err := strconv.Atoi(os.Args[3])
	if err != nil {
		fmt.Printf("无效的ID: %s\n", os.Args[3])
		return
	}

	db := database.GetDB()
	if err := db.Delete(&models.ForwardTarget{}, id).Error; err != nil {
		fmt.Printf("删除转发对象失败: %v\n", err)
		return
	}

	fmt.Printf("转发对象 [ID: %d] 删除成功\n", id)
}

func toggleTarget() {
	if len(os.Args) < 4 {
		fmt.Println("使用方法: target toggle <id>")
		return
	}

	id, err := strconv.Atoi(os.Args[3])
	if err != nil {
		fmt.Printf("无效的ID: %s\n", os.Args[3])
		return
	}

	db := database.GetDB()
	var target models.ForwardTarget
	if err := db.First(&target, id).Error; err != nil {
		fmt.Printf("转发对象不存在: %v\n", err)
		return
	}

	newStatus := !target.Active
	if err := db.Model(&target).Update("active", newStatus).Error; err != nil {
		fmt.Printf("切换状态失败: %v\n", err)
		return
	}

	status := "禁用"
	if newStatus {
		status = "启用"
	}
	fmt.Printf("转发对象 [ID: %d] 状态已切换为: %s\n", id, status)
}
