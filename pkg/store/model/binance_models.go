package model

import (
	"time"
)

// BinanceDepositRecord 币安充值记录
type BinanceDepositRecord struct {
	BaseModel
	UserID        uint      `gorm:"not null;index" json:"user_id"`
	TxID          string    `gorm:"size:100;uniqueIndex;not null" json:"tx_id"`
	Amount        string    `gorm:"size:50;not null" json:"amount"`
	Coin          string    `gorm:"size:20;not null" json:"coin"`
	Network       string    `gorm:"size:50;not null" json:"network"`
	Address       string    `gorm:"size:100;not null" json:"address"`
	AddressTag    string    `gorm:"size:50" json:"address_tag"`
	Confirmations int       `gorm:"default:0" json:"confirmations"`
	Status        string    `gorm:"size:20;default:'pending'" json:"status"` // pending, confirmed, completed, failed
	InsertTime    int64     `json:"insert_time"`                             // 币安记录时间
	ConfirmedAt   *time.Time `json:"confirmed_at"`
	User          User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// BinanceWithdrawRecord 币安提现记录
type BinanceWithdrawRecord struct {
	BaseModel
	UserID         uint       `gorm:"not null;index" json:"user_id"`
	WithdrawID     string     `gorm:"size:100;index" json:"withdraw_id"`      // 币安提现ID
	TxID           string     `gorm:"size:100;index" json:"tx_id"`
	Amount         string     `gorm:"size:50;not null" json:"amount"`
	Fee            string     `gorm:"size:50;not null" json:"fee"`
	Coin           string     `gorm:"size:20;not null" json:"coin"`
	Network        string     `gorm:"size:50;not null" json:"network"`
	Address        string     `gorm:"size:100;not null" json:"address"`
	AddressTag     string     `gorm:"size:50" json:"address_tag"`
	Status         string     `gorm:"size:20;default:'pending'" json:"status"` // pending, approved, processing, completed, failed, rejected, cancelled
	Message        string     `gorm:"size:500" json:"message"`
	ApplyTime      int64      `json:"apply_time"`       // 申请时间
	CompleteTime   *int64     `json:"complete_time"`    // 完成时间
	ApprovedBy     uint       `json:"approved_by"`      // 审核人ID
	ApprovedAt     *time.Time `json:"approved_at"`      // 审核时间
	ProcessedAt    *time.Time `json:"processed_at"`     // 处理时间
	CompletedAt    *time.Time `json:"completed_at"`     // 完成时间
	User           User       `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// BinanceUserBalance 用户币安余额
type BinanceUserBalance struct {
	BaseModel
	UserID    uint   `gorm:"uniqueIndex:idx_user_coin;not null" json:"user_id"`
	Coin      string `gorm:"uniqueIndex:idx_user_coin;size:20;not null" json:"coin"`
	Available string `gorm:"size:50;default:'0'" json:"available"` // 可用余额
	Frozen    string `gorm:"size:50;default:'0'" json:"frozen"`    // 冻结余额
	Total     string `gorm:"size:50;default:'0'" json:"total"`     // 总余额
	User      User   `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// BinanceDepositAddress 用户充值地址映射
type BinanceDepositAddress struct {
	BaseModel
	UserID  uint   `gorm:"uniqueIndex:idx_user_coin_network;not null" json:"user_id"`
	Coin    string `gorm:"uniqueIndex:idx_user_coin_network;size:20;not null" json:"coin"`
	Network string `gorm:"uniqueIndex:idx_user_coin_network;size:50;not null" json:"network"`
	Address string `gorm:"size:100;not null" json:"address"`
	Tag     string `gorm:"size:50" json:"tag"`
	User    User   `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// TableName 指定表名
func (BinanceDepositRecord) TableName() string {
	return "binance_deposit_records"
}

func (BinanceWithdrawRecord) TableName() string {
	return "binance_withdraw_records"
}

func (BinanceUserBalance) TableName() string {
	return "binance_user_balances"
}

func (BinanceDepositAddress) TableName() string {
	return "binance_deposit_addresses"
}
