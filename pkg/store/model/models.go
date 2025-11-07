package model

import (
	"time"

	"gorm.io/gorm"
)

// BaseModel 基础模型
// 所有数据模型都应该继承此结构
type BaseModel struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// User 用户模型示例
type User struct {
	BaseModel
	Username    string     `gorm:"uniqueIndex;size:50;not null" json:"username" example:"john_doe"`
	Email       string     `gorm:"uniqueIndex;size:100" json:"email" example:"john@example.com"`
	Password    string     `gorm:"size:100;not null" json:"-"` // 密码不在JSON中返回
	Avatar      string     `gorm:"size:255" json:"avatar" example:"https://example.com/avatar.jpg"`
	Status      int        `gorm:"default:1" json:"status" example:"1"` // 1:正常 0:禁用
	LastLoginAt *time.Time `json:"last_login_at"`
}
