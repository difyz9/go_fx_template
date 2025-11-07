package model

import (
	"time"

	"gorm.io/gorm"
)

// WalletAddressStatus 钱包地址状态
type WalletAddressStatus int

const (
	WalletAddressStatusEnabled  WalletAddressStatus = 1 // 启用
	WalletAddressStatusDisabled WalletAddressStatus = 2 // 禁用
)

// WalletAddress 钱包地址模型
type WalletAddress struct {
	ID          uint64              `gorm:"primaryKey;autoIncrement" json:"id"`
	Token       string              `gorm:"column:token;type:varchar(50);uniqueIndex;not null" json:"token" comment:"钱包地址"`
	Network     string              `gorm:"column:network;type:varchar(20);index;not null" json:"network" comment:"网络类型"`
	Status      WalletAddressStatus `gorm:"column:status;type:int;default:1;index;not null" json:"status" comment:"状态：1-启用，2-禁用"`
	Balance     float64             `gorm:"column:balance;type:decimal(19,4);default:0" json:"balance" comment:"余额"`
	LastCheckAt *time.Time          `gorm:"column:last_check_at;type:timestamp" json:"last_check_at,omitempty" comment:"最后检查时间"`
	Description string              `gorm:"column:description;type:varchar(255)" json:"description,omitempty" comment:"描述"`
	CreatedAt   time.Time           `gorm:"column:created_at;type:timestamp;default:CURRENT_TIMESTAMP" json:"created_at" comment:"创建时间"`
	UpdatedAt   time.Time           `gorm:"column:updated_at;type:timestamp;default:CURRENT_TIMESTAMP" json:"updated_at" comment:"更新时间"`
	DeletedAt   gorm.DeletedAt      `gorm:"column:deleted_at;type:timestamp;index" json:"deleted_at,omitempty" comment:"删除时间"`
}

// TableName 指定表名
func (WalletAddress) TableName() string {
	return "cw_wallet_addresses"
}

// BeforeCreate GORM钩子：创建前
func (w *WalletAddress) BeforeCreate(tx *gorm.DB) error {
	now := time.Now()
	w.CreatedAt = now
	w.UpdatedAt = now
	return nil
}

// BeforeUpdate GORM钩子：更新前
func (w *WalletAddress) BeforeUpdate(tx *gorm.DB) error {
	w.UpdatedAt = time.Now()
	return nil
}

// GetStatusText 获取状态文本
func (s WalletAddressStatus) GetStatusText() string {
	switch s {
	case WalletAddressStatusEnabled:
		return "启用"
	case WalletAddressStatusDisabled:
		return "禁用"
	default:
		return "未知"
	}
}

// IsEnabled 判断钱包是否启用
func (w *WalletAddress) IsEnabled() bool {
	return w.Status == WalletAddressStatusEnabled
}

// IsDisabled 判断钱包是否禁用
func (w *WalletAddress) IsDisabled() bool {
	return w.Status == WalletAddressStatusDisabled
}

// Enable 启用钱包
func (w *WalletAddress) Enable() {
	w.Status = WalletAddressStatusEnabled
}

// Disable 禁用钱包
func (w *WalletAddress) Disable() {
	w.Status = WalletAddressStatusDisabled
}

// UpdateBalance 更新余额
func (w *WalletAddress) UpdateBalance(balance float64) {
	w.Balance = balance
	now := time.Now()
	w.LastCheckAt = &now
}
