package types

import "fmt"

// AppConfig 应用程序配置
type AppConfig struct {
	Path        string      `toml:"-"`
	Listen      string      `toml:"listen"`
	Environment string      `toml:"environment"`
	Debug       bool        `toml:"debug"`
	AppURI      string      `toml:"app_uri"`
	Database    Database    `toml:"database"`
	Redis       RedisConfig `toml:"redis"`
	Auth        AuthConfig  `toml:"auth"`
	External    External    `toml:"external"`
	Order       OrderConfig `toml:"order"`
}

// Database 数据库配置
type Database struct {
	Type     string `toml:"type"` // postgres, mysql, sqlite
	Host     string `toml:"host"`
	Port     int    `toml:"port"`
	Username string `toml:"username"`
	Password string `toml:"password"`
	Database string `toml:"database"`
	SSLMode  string `toml:"ssl_mode"`
	Timezone string `toml:"timezone"`
}

// RedisConfig Redis配置
type RedisConfig struct {
	Host     string `toml:"host"`
	Port     int    `toml:"port"`
	Password string `toml:"password"`
	DB       int    `toml:"db"`
}

// AuthConfig 认证配置
type AuthConfig struct {
	JWTSecret     string `toml:"jwt_secret"`
	JWTExpiration int    `toml:"jwt_expiration"` // 小时
	SessionSecret string `toml:"session_secret"`
}

// External 外部服务配置
type External struct {
	NowNodesAPIKey string        `toml:"nownodes_api_key"`
	Binance        BinanceConfig `toml:"binance"`
}

// BinanceConfig 币安配置
type BinanceConfig struct {
	APIKey                string   `toml:"api_key"`
	SecretKey             string   `toml:"secret_key"`
	BaseURL               string   `toml:"base_url"`
	MinDepositAmount      float64  `toml:"min_deposit_amount"`
	DepositConfirmations  int      `toml:"deposit_confirmations"`
	MinWithdrawAmount     float64  `toml:"min_withdraw_amount"`
	MaxWithdrawAmount     float64  `toml:"max_withdraw_amount"`
	WithdrawFee           float64  `toml:"withdraw_fee"`
	DailyWithdrawLimit    float64  `toml:"daily_withdraw_limit"`
	Networks              []string `toml:"networks"`
	DefaultNetwork        string   `toml:"default_network"`
	EnableDepositMonitor  bool     `toml:"enable_deposit_monitor"`
	MonitorInterval       int      `toml:"monitor_interval"` // 秒
	EnableAutoWithdraw    bool     `toml:"enable_auto_withdraw"`
}

// OrderConfig 订单配置
type OrderConfig struct {
	MinAmount         float64 `toml:"min_amount"`           // 最小金额
	MaxAmount         float64 `toml:"max_amount"`           // 最大金额
	ExpirationTime    int     `toml:"expiration_time"`      // 过期时间(分钟)
	CallbackTimeout   int     `toml:"callback_timeout"`     // 回调超时(秒)
	MaxCallbackNum    int     `toml:"max_callback_num"`     // 最大回调次数
	APISecret         string  `toml:"api_secret"`           // API密钥
	NowNodesAPIKey    string  `toml:"nownodes_api_key"`     // NowNodes API Key
	EnableListener    bool    `toml:"enable_listener"`      // 是否启用区块链监听
	ListenerInterval  int     `toml:"listener_interval"`    // 监听间隔(秒)
	MaxBlocksPerScan  int     `toml:"max_blocks_per_scan"`  // 单次最多扫描区块数
	EnableScheduler   bool    `toml:"enable_scheduler"`     // 是否启用定时任务
}

// GetDSN 获取数据库连接字符串
func (d Database) GetDSN() string {
	switch d.Type {
	case "postgres":
		return fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=%s TimeZone=%s",
			d.Host, d.Username, d.Password, d.Database, d.Port, d.SSLMode, d.Timezone)
	case "mysql":
		return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			d.Username, d.Password, d.Host, d.Port, d.Database)
	default:
		return ""
	}
}

// GetRedisAddr 获取Redis地址
func (r RedisConfig) GetRedisAddr() string {
	return fmt.Sprintf("%s:%d", r.Host, r.Port)
}
