package model

import (
	"time"

	"gorm.io/gorm"
)

// OrderStatus 订单状态
type OrderStatus int

const (
	OrderStatusPending  OrderStatus = 1 // 待支付
	OrderStatusPaid     OrderStatus = 2 // 已支付
	OrderStatusExpired  OrderStatus = 3 // 已过期
	OrderStatusCanceled OrderStatus = 4 // 已取消
)

// CallbackConfirm 回调确认状态
type CallbackConfirm int

const (
	CallbackConfirmed   CallbackConfirm = 1 // 已确认
	CallbackUnconfirmed CallbackConfirm = 2 // 未确认
)

// CallbackStatus 回调发送状态
type CallbackStatus int

const (
	CallbackStatusPending CallbackStatus = 0 // 未发送
	CallbackStatusSuccess CallbackStatus = 1 // 成功
	CallbackStatusFailed  CallbackStatus = 2 // 失败
)

// Order 订单模型
type Order struct {
	ID                   uint64          `gorm:"primaryKey;autoIncrement" json:"id"`
	TradeID              string          `gorm:"column:trade_id;type:varchar(32);uniqueIndex;not null" json:"trade_id" comment:"系统交易订单号"`
	OrderID              string          `gorm:"column:order_id;type:varchar(32);uniqueIndex;not null" json:"order_id" comment:"商户订单号"`
	BlockTransactionID   string          `gorm:"column:block_transaction_id;type:varchar(128);index" json:"block_transaction_id,omitempty" comment:"区块链交易哈希"`
	ActualAmount         float64         `gorm:"column:actual_amount;type:decimal(19,4);not null" json:"actual_amount" comment:"实际需要支付的金额"`
	Amount               float64         `gorm:"column:amount;type:decimal(19,4);not null" json:"amount" comment:"订单金额"`
	Token                string          `gorm:"column:token;type:varchar(50);index;not null" json:"token" comment:"收款钱包地址"`
	Network              string          `gorm:"column:network;type:varchar(20);not null" json:"network" comment:"网络类型"`
	Status               OrderStatus     `gorm:"column:status;type:int;default:1;index;not null" json:"status" comment:"订单状态：1-待支付，2-已支付，3-已过期，4-已取消"`
	NotifyURL            string          `gorm:"column:notify_url;type:varchar(255)" json:"notify_url,omitempty" comment:"异步回调地址"`
	RedirectURL          string          `gorm:"column:redirect_url;type:varchar(255)" json:"redirect_url,omitempty" comment:"同步回调地址"`
	CallbackNum          int             `gorm:"column:callback_num;type:int;default:0" json:"callback_num" comment:"回调次数"`
	CallbackConfirm      CallbackConfirm `gorm:"column:callback_confirm;type:int;default:2" json:"callback_confirm" comment:"回调确认：1-已确认，2-未确认"`
	ExpiredAt            *time.Time      `gorm:"column:expired_at;type:timestamp" json:"expired_at,omitempty" comment:"过期时间"`
	PaidAt               *time.Time      `gorm:"column:paid_at;type:timestamp" json:"paid_at,omitempty" comment:"支付时间"`
	CreatedAt            time.Time       `gorm:"column:created_at;type:timestamp;default:CURRENT_TIMESTAMP" json:"created_at" comment:"创建时间"`
	UpdatedAt            time.Time       `gorm:"column:updated_at;type:timestamp;default:CURRENT_TIMESTAMP" json:"updated_at" comment:"更新时间"`
	DeletedAt            gorm.DeletedAt  `gorm:"column:deleted_at;type:timestamp;index" json:"deleted_at,omitempty" comment:"删除时间"`
}

// TableName 指定表名
func (Order) TableName() string {
	return "cw_orders"
}

// BeforeCreate GORM钩子：创建前
func (o *Order) BeforeCreate(tx *gorm.DB) error {
	now := time.Now()
	o.CreatedAt = now
	o.UpdatedAt = now
	return nil
}

// BeforeUpdate GORM钩子：更新前
func (o *Order) BeforeUpdate(tx *gorm.DB) error {
	o.UpdatedAt = time.Now()
	return nil
}

// GetStatusText 获取订单状态文本
func (s OrderStatus) GetStatusText() string {
	switch s {
	case OrderStatusPending:
		return "待支付"
	case OrderStatusPaid:
		return "已支付"
	case OrderStatusExpired:
		return "已过期"
	case OrderStatusCanceled:
		return "已取消"
	default:
		return "未知"
	}
}

// IsValidStatus 验证订单状态是否有效
func (s OrderStatus) IsValidStatus() bool {
	return s >= OrderStatusPending && s <= OrderStatusCanceled
}

// CanTransitionTo 判断订单状态是否可以转换到目标状态
func (s OrderStatus) CanTransitionTo(target OrderStatus) bool {
	// 待支付 -> 已支付、已过期、已取消
	if s == OrderStatusPending {
		return target == OrderStatusPaid || target == OrderStatusExpired || target == OrderStatusCanceled
	}
	// 其他状态不允许转换
	return false
}
