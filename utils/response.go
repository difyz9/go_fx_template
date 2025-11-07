package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// APIResponse 统一API响应结构
type APIResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// Response 统一响应结构（向后兼容）
type Response = APIResponse

// PaginationResponse 分页响应结构
type PaginationResponse struct {
	Data       interface{} `json:"data"`
	Page       int         `json:"page"`
	Limit      int         `json:"limit"`
	Total      int64       `json:"total"`
	TotalPages int64       `json:"total_pages"`
}

// Success 成功响应
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "success",
		Data:    data,
	})
}

// SuccessWithMessage 带消息的成功响应
func SuccessWithMessage(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: message,
		Data:    data,
	})
}

// Error 错误响应
func Error(c *gin.Context, code int, message string) {
	c.JSON(http.StatusOK, Response{
		Code:    code,
		Message: message,
	})
}

// ErrorWithData 带数据的错误响应
func ErrorWithData(c *gin.Context, code int, message string, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    code,
		Message: message,
		Data:    data,
	})
}

// BadRequest 400错误
func BadRequest(c *gin.Context, message string) {
	Error(c, http.StatusBadRequest, message)
}

// Unauthorized 401错误
func Unauthorized(c *gin.Context, message string) {
	Error(c, http.StatusUnauthorized, message)
}

// Forbidden 403错误
func Forbidden(c *gin.Context, message string) {
	Error(c, http.StatusForbidden, message)
}

// NotFound 404错误
func NotFound(c *gin.Context, message string) {
	Error(c, http.StatusNotFound, message)
}

// InternalServerError 500错误
func InternalServerError(c *gin.Context, message string) {
	Error(c, http.StatusInternalServerError, message)
}

// 订单系统错误码
const (
	// 订单相关错误码
	CodeOrderExists       = 10001 // 订单已存在
	CodeOrderNotFound     = 10002 // 订单不存在
	CodeOrderExpired      = 10003 // 订单已过期
	CodeOrderPaid         = 10004 // 订单已支付
	CodeAmountInvalid     = 10005 // 金额无效
	CodeNoAvailableWallet = 10006 // 无可用钱包

	// 钱包相关错误码
	CodeWalletExists     = 20001 // 钱包地址已存在
	CodeWalletNotFound   = 20002 // 钱包地址不存在
	CodeWalletDisabled   = 20003 // 钱包已禁用
	CodeBalanceNotEnough = 20004 // 余额不足

	// 交易相关错误码
	CodeTransactionExists   = 30001 // 交易已存在
	CodeTransactionNotFound = 30002 // 交易不存在
	CodeTransactionFailed   = 30003 // 交易失败

	// 签名相关错误码
	CodeSignatureInvalid = 40001 // 签名无效
	CodeSignatureExpired = 40002 // 签名已过期
)

// GetErrorMessage 获取错误消息
func GetErrorMessage(code int) string {
	messages := map[int]string{
		CodeOrderExists:       "订单已存在",
		CodeOrderNotFound:     "订单不存在",
		CodeOrderExpired:      "订单已过期",
		CodeOrderPaid:         "订单已支付",
		CodeAmountInvalid:     "金额无效",
		CodeNoAvailableWallet: "无可用钱包地址",
		CodeWalletExists:      "钱包地址已存在",
		CodeWalletNotFound:    "钱包地址不存在",
		CodeWalletDisabled:    "钱包已禁用",
		CodeBalanceNotEnough:  "余额不足",
		CodeTransactionExists: "交易已存在",
		CodeTransactionNotFound: "交易不存在",
		CodeTransactionFailed: "交易失败",
		CodeSignatureInvalid:  "签名无效",
		CodeSignatureExpired:  "签名已过期",
	}
	if msg, ok := messages[code]; ok {
		return msg
	}
	return "未知错误"
}

// NewSuccessResponseWithID 创建带请求ID的成功响应
type ResponseWithID struct {
	StatusCode int         `json:"status_code"`
	Message    string      `json:"message"`
	Data       interface{} `json:"data,omitempty"`
	RequestID  string      `json:"request_id"`
}

// SuccessWithRequestID 带请求ID的成功响应
func SuccessWithRequestID(c *gin.Context, data interface{}, requestID string) {
	c.JSON(http.StatusOK, ResponseWithID{
		StatusCode: 200,
		Message:    "success",
		Data:       data,
		RequestID:  requestID,
	})
}

// ErrorWithRequestID 带请求ID的错误响应
func ErrorWithRequestID(c *gin.Context, code int, message string, requestID string) {
	if message == "" {
		message = GetErrorMessage(code)
	}
	c.JSON(http.StatusOK, ResponseWithID{
		StatusCode: code,
		Message:    message,
		RequestID:  requestID,
	})
}