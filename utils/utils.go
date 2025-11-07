package utils

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strings"
	"time"
)

// MD5 计算MD5哈希
func MD5(text string) string {
	hash := md5.Sum([]byte(text))
	return hex.EncodeToString(hash[:])
}

// GenerateSignature 生成API签名
// 签名算法：MD5(参数按字母排序拼接+api_secret)
func GenerateSignature(params map[string]interface{}, apiSecret string) string {
	// 移除signature字段
	delete(params, "signature")

	// 获取所有key并排序
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// 拼接参数
	var builder strings.Builder
	for i, k := range keys {
		if i > 0 {
			builder.WriteString("&")
		}
		builder.WriteString(fmt.Sprintf("%s=%v", k, params[k]))
	}
	builder.WriteString(apiSecret)

	// 计算MD5
	return MD5(builder.String())
}

// VerifySignature 验证API签名
func VerifySignature(params map[string]interface{}, signature, apiSecret string) bool {
	expectedSignature := GenerateSignature(params, apiSecret)
	return expectedSignature == signature
}

// GenerateTradeID 生成系统交易订单号
// 格式: T + 年月日时分秒(14位) + 随机数(4位)
// 例如: T20250126123456001
func GenerateTradeID() string {
	now := time.Now()
	return fmt.Sprintf("T%s%04d", now.Format("20060102150405"), rand.Intn(10000))
}

// GenerateRequestID 生成请求ID
// 格式: R + 年月日时分秒(14位) + 随机数(4位)
// 例如: R20250126123456001
func GenerateRequestID() string {
	now := time.Now()
	return fmt.Sprintf("R%s%04d", now.Format("20060102150405"), rand.Intn(10000))
}

// FormatAmount 格式化金额（保留4位小数）
func FormatAmount(amount float64) float64 {
	return math.Round(amount*10000) / 10000
}

// GenerateActualAmount 生成实际支付金额（基础金额 + 随机差异）
// 用于实现金额差异化，避免多个订单使用相同金额
// precision: 精度偏移量，通常从0开始递增
// 例如: baseAmount=10.5, precision=0 -> 10.5000
//       baseAmount=10.5, precision=1 -> 10.5001
//       baseAmount=10.5, precision=2 -> 10.5002
func GenerateActualAmount(baseAmount float64, precision int) float64 {
	delta := float64(precision) * 0.0001
	return FormatAmount(baseAmount + delta)
}

// IsAmountEqual 比较两个金额是否相等（考虑精度误差）
func IsAmountEqual(amount1, amount2 float64) bool {
	diff := math.Abs(amount1 - amount2)
	return diff < 0.00001
}

// CalculatePagination 计算分页信息
// 返回: page, pageSize, totalPage, offset
func CalculatePagination(page, pageSize int, total int64) (int, int, int, int64) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	totalPage := int(math.Ceil(float64(total) / float64(pageSize)))
	offset := int64((page - 1) * pageSize)

	return page, pageSize, totalPage, offset
}

// TimeToTimestamp 时间转时间戳（秒）
func TimeToTimestamp(t time.Time) int64 {
	return t.Unix()
}

// TimestampToTime 时间戳（秒）转时间
func TimestampToTime(timestamp int64) time.Time {
	return time.Unix(timestamp, 0)
}

// InArray 检查值是否在数组中
func InArray(needle interface{}, haystack interface{}) bool {
	switch h := haystack.(type) {
	case []string:
		for _, v := range h {
			if v == needle {
				return true
			}
		}
	case []int:
		for _, v := range h {
			if v == needle {
				return true
			}
		}
	case []int64:
		for _, v := range h {
			if v == needle {
				return true
			}
		}
	}
	return false
}

// GenerateRandomString 生成指定长度的随机字符串
func GenerateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

// TruncateString 截断字符串
func TruncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// ParseTimeString 解析时间字符串
func ParseTimeString(timeStr string) (time.Time, error) {
	layouts := []string{
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05Z07:00",
		"2006-01-02",
		time.RFC3339,
		time.RFC3339Nano,
	}

	var lastErr error
	for _, layout := range layouts {
		t, err := time.Parse(layout, timeStr)
		if err == nil {
			return t, nil
		}
		lastErr = err
	}

	return time.Time{}, lastErr
}

// init 初始化随机数种子
func init() {
	rand.Seed(time.Now().UnixNano())
}
