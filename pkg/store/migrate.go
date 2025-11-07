package store

import (
	"github.com/difyz9/go_fx_template/pkg/store/model"
	"gorm.io/gorm"
)

// MigrateDatabase 自动迁移数据库表
// GORM 会根据模型定义自动创建或更新表结构
func MigrateDatabase(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.User{},
		// 在这里添加其他模型
	)
}
