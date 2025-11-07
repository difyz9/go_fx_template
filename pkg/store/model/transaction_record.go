package model

import (
	"time"

	"gorm.io/gorm"
)

// TransactionStatus 交易状态
type TransactionStatus string

const (
	TransactionStatusPending   TransactionStatus = "pending"   // 待确认
	TransactionStatusConfirmed TransactionStatus = "confirmed" // 已确认
	TransactionStatusFailed    TransactionStatus = "failed"    // 失败
)

// TransactionRecord 交易记录模型
type TransactionRecord struct {
	ID          uint64            `gorm:"primaryKey;autoIncrement" json:"id"`
	TxHash      string            `gorm:"column:tx_hash;type:varchar(128);uniqueIndex;not null" json:"tx_hash" comment:"交易哈希"`
	FromAddress string            `gorm:"column:from_address;type:varchar(50);index;not null" json:"from_address" comment:"发送地址"`
	ToAddress   string            `gorm:"column:to_address;type:varchar(50);index;not null" json:"to_address" comment:"接收地址"`
	Amount      float64           `gorm:"column:amount;type:decimal(19,4);not null" json:"amount" comment:"交易金额"`
	Network     string            `gorm:"column:network;type:varchar(20);not null" json:"network" comment:"网络类型"`
	Status      TransactionStatus `gorm:"column:status;type:varchar(20);not null" json:"status" comment:"交易状态"`
	BlockNumber int64             `gorm:"column:block_number;type:bigint" json:"block_number,omitempty" comment:"区块高度"`
	OrderID     string            `gorm:"column:order_id;type:varchar(32);index" json:"order_id,omitempty" comment:"关联订单号"`
	Timestamp   time.Time         `gorm:"column:timestamp;type:timestamp;not null" json:"timestamp" comment:"交易时间"`
	CreatedAt   time.Time         `gorm:"column:created_at;type:timestamp;default:CURRENT_TIMESTAMP" json:"created_at" comment:"创建时间"`
	DeletedAt   gorm.DeletedAt    `gorm:"column:deleted_at;type:timestamp;index" json:"deleted_at,omitempty" comment:"删除时间"`
}

// TableName 指定表名
func (TransactionRecord) TableName() string {
	return "cw_transaction_records"
}

// BeforeCreate GORM钩子：创建前
func (t *TransactionRecord) BeforeCreate(tx *gorm.DB) error {
	t.CreatedAt = time.Now()
	return nil
}

// GetStatusText 获取交易状态文本
func (s TransactionStatus) GetStatusText() string {
	switch s {
	case TransactionStatusPending:
		return "待确认"
	case TransactionStatusConfirmed:
		return "已确认"
	case TransactionStatusFailed:
		return "失败"
	default:
		return "未知"
	}
}

// IsPending 判断交易是否待确认
func (t *TransactionRecord) IsPending() bool {
	return t.Status == TransactionStatusPending
}

// IsConfirmed 判断交易是否已确认
func (t *TransactionRecord) IsConfirmed() bool {
	return t.Status == TransactionStatusConfirmed
}

// IsFailed 判断交易是否失败
func (t *TransactionRecord) IsFailed() bool {
	return t.Status == TransactionStatusFailed
}

// MarkAsConfirmed 标记为已确认
func (t *TransactionRecord) MarkAsConfirmed(blockNumber int64) {
	t.Status = TransactionStatusConfirmed
	t.BlockNumber = blockNumber
}

// MarkAsFailed 标记为失败
func (t *TransactionRecord) MarkAsFailed() {
	t.Status = TransactionStatusFailed
}
