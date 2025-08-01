package database

import (
	"email-forward-system/models"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// InitDatabase 初始化数据库连接
func InitDatabase(databaseURL string) error {
	var err error

	// 连接数据库
	DB, err = gorm.Open(mysql.Open(databaseURL), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})

	if err != nil {
		return err
	}

	// 自动迁移数据库结构
	err = DB.AutoMigrate(
		&models.ForwardTarget{},
		&models.EmailLog{},
	)

	if err != nil {
		return err
	}

	log.Println("Database connected and migrated successfully")
	return nil
}

// GetDB 获取数据库实例
func GetDB() *gorm.DB {
	return DB
}
