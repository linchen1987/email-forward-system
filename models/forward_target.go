package models

import (
	"gorm.io/gorm"
	"time"
)

// ForwardTarget 转发对象表
type ForwardTarget struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" gorm:"not null;unique" comment:"转发对象名称"`
	Email     string    `json:"email" gorm:"not null" comment:"目标邮箱地址"`
	Keywords  string    `json:"keywords" comment:"关联的关键字，多个用逗号分隔"`
	Active    bool      `json:"active" gorm:"default:true" comment:"是否启用"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

// TableName 指定表名
func (ForwardTarget) TableName() string {
	return "forward_targets"
}