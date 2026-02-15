package repository

import (
	"fmt"

	"github.com/zolagz/ytb2bili/internal/repository/model"
	"gorm.io/gorm"
)

// MigrateDatabase 自动迁移数据库表
func MigrateDatabase(db *gorm.DB) error {
	fmt.Println("� 开始数据库迁移...")
	fmt.Println("📦 开始 GORM AutoMigrate...")
	
	// 自动迁移数据表
	if err := db.AutoMigrate(
		&model.User{},
		&model.Video{},
		&model.App{},
	); err != nil {
		return err
	}
	
	fmt.Println("✅ AutoMigrate 完成")

	// 初始化种子数据
	fmt.Println("📝 检查初始数据...")
	return seedInitialData(db)
}

// seedInitialData 初始化种子数据
func seedInitialData(db *gorm.DB) error {
	fmt.Println("🔍 检查用户数量...")
	
	// 检查是否有用户
	var count int64
	if err := db.Model(&model.User{}).Count(&count).Error; err != nil {
		fmt.Printf("⚠️ 检查用户数量失败: %v\n", err)
		return fmt.Errorf("检查用户数量失败: %w", err)
	}

	fmt.Printf("📊 当前用户数: %d\n", count)
	
	if count == 0 {
		fmt.Println("🌟 数据库为空，正在创建初始管理员用户...")
		user := model.User{
			Username: "admin",
			Email:    "admin@126.com",
			Role:     "admin",
			Status:   1,
		}
		if err := db.Create(&user).Error; err != nil {
			return fmt.Errorf("创建初始用户失败: %w", err)
		}
		fmt.Println("✅ 初始管理员创建成功: admin@126.com")
	} else {
		fmt.Printf("✅ 已有 %d 个用户，跳过初始化\n", count)
	}
	return nil
}
