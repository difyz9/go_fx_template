package model

import (
	"time"

	"gorm.io/gorm"
)

// BaseModel 基础模型
type BaseModel struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// User 用户模型 - 核心用户信息
type User struct {
	BaseModel
	FirebaseUID string     `gorm:"uniqueIndex;size:128;not null" json:"firebase_uid"` // Firebase UID（主要认证方式）
	Email       string     `gorm:"uniqueIndex;size:100" json:"email"`                  // 邮箱（可选）
	Username    string     `gorm:"size:100" json:"username"`                           // 用户名
	Avatar      string     `gorm:"size:500" json:"avatar"`                             // 头像URL
	Role        string     `gorm:"size:20;default:user;index" json:"role"`            // 用户角色: admin/user
	Status      int        `gorm:"default:1" json:"status"`                            // 状态: 1-启用 0-禁用
	LastLoginAt *time.Time `json:"last_login_at"`                                       // 最后登录时间
}

// TableName 指定表名
func (User) TableName() string {
	return "tb_users"
}

// Video 视频信息表 - 核心视频元数据
type Video struct {
	BaseModel
	UserID      string     `gorm:"size:128;index;not null" json:"user_id"`           // Firebase用户ID
	VideoID     string     `gorm:"size:100;uniqueIndex;not null" json:"video_id"`     // 视频ID（YouTube ID等）
	Platform    string     `gorm:"size:20;index" json:"platform"`                     // 来源平台: youtube/bilibili等
	URL         string     `gorm:"size:500;not null" json:"url"`                      // 原始视频URL
	Title       string     `gorm:"size:500" json:"title"`                             // 视频标题
	Description string     `gorm:"type:text" json:"description"`                      // 视频描述
	Thumbnail   string     `gorm:"size:500" json:"thumbnail"`                         // 缩略图URL
	Duration    float64    `gorm:"type:float" json:"duration"`                        // 视频时长（秒）
	Status      string     `gorm:"size:20;index" json:"status"`                      // 处理状态: pending/processing/completed/failed
	RetryCount  int        `gorm:"default:0" json:"retry_count"`                     // 重试次数
	PublishedAt *time.Time `gorm:"column:published_at;index" json:"published_at"`     // 视频发布时间
	
	// 文件路径
	VideoPath    string `gorm:"column:video_path;size:500" json:"video_path"`       // 本地视频文件路径
	SubtitlePath string `gorm:"column:subtitle_path;size:500" json:"subtitle_path"` // 字幕文件路径
}

// TableName 指定表名
func (Video) TableName() string {
	return "tb_videos"
}

// App 应用/客户端模型 - API密钥管理
type App struct {
	BaseModel
	AppID     string `gorm:"uniqueIndex;size:64;not null" json:"app_id"` // 应用ID
	AppSecret string `gorm:"size:128;not null" json:"-"`                 // 应用密钥
	Name      string `gorm:"size:100;not null" json:"name"`              // 应用名称
	OwnerID   string `gorm:"size:128;index;not null" json:"owner_id"`    // 所属用户Firebase UID
	Status    int    `gorm:"default:1" json:"status"`                    // 状态: 1-启用 0-禁用
}

// TableName 指定表名
func (App) TableName() string {
	return "tb_apps"
}
