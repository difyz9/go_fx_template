package config

import (
	"bytes"
	"fmt"
	"log"
	"net/url"
	"os"

	"github.com/BurntSushi/toml"
)

// AppConfig is the runtime configuration for the app.
type AppConfig struct {
	Path     string `toml:"-"` // 配置文件路径，不保存到 toml
	Debug    bool   `toml:"debug"`
	
	Server   ServerConfig    `toml:"server"`
	Database DatabaseConfig  `toml:"database"`
	TikHub   TikHubConfig    `toml:"tikhub"`
	Firebase FirebaseConfig  `toml:"firebase"`
	Product  AppAuthConfig   `toml:"product"`
	Payment  PaymentConfig   `toml:"payment"`
	Analytics AnalyticsConfig `toml:"analytics"`
	Updater  UpdaterConfig   `toml:"updater"`
	Billing  BillingConfig   `toml:"billing"`
	TenCosConfig *TencentCosConfig `toml:"tencent_cos,omitempty"`
	Workflow WorkflowConfig  `toml:"workflow"`
	TTS      TTSConfig       `toml:"tts"`
}

type ServerConfig struct {
	Host       string `toml:"host"`
	Port       int    `toml:"port"`
	StaticDir  string `toml:"static_dir"`  // 静态文件目录（视频、字幕等）
	StaticPath string `toml:"static_path"` // 静态文件访问路径，如 "/static"
}

type DatabaseConfig struct {
	Type        string `toml:"type"`
	Host        string `toml:"host"`
	Port        int    `toml:"port"`
	User        string `toml:"user"`
	Password    string `toml:"password"`
	DBName      string `toml:"db_name"`
	SSLMode     string `toml:"ssl_mode"`
	Timezone    string `toml:"timezone"`
	Path        string `toml:"path"` // sqlite path
	TablePrefix string `toml:"table_prefix"`
	AutoMigrate bool   `toml:"auto_migrate"`
}

type TikHubConfig struct {
	APIKey  string `toml:"api_key"`
	BaseURL string `toml:"base_url"`
}

type TencentCosConfig struct {
	Enabled      bool   `toml:"enabled"` // 是否启用腾讯云 COS 存储
	CosBucketURL string `toml:"bucket_url"`
	CosSecretId  string `toml:"secret_id"`
	CosSecretKey string `toml:"secret_key"`
	CosRegion    string `toml:"region"`
	CosBucket    string `toml:"bucket"`
	SubAppId     string `toml:"sub_app_id"`
	CosUrL       string `toml:"cos_url"`
}

// BaiduTransConfig 百度翻译服务配置
type BaiduTransConfig struct {
	Enabled   bool   `toml:"enabled"`    // 是否启用翻译服务
	AppId     string `toml:"app_id"`     // 百度翻译AppID
	SecretKey string `toml:"secret_key"` // 百度翻译密钥
	Endpoint  string `toml:"endpoint"`   // API端点
}

type FirebaseConfig struct {
	CredentialsPath string `toml:"credentials_path"`
	ProjectID       string `toml:"project_id"`
	Enabled         bool   `toml:"enabled"`
}

type AppAuthConfig struct {
	BaseURL           string `toml:"base_url"` // pay-unify-backend API地址
	AppID             string `toml:"app_id"`   // 应用ID
	AppSecret         string `toml:"app_secret"` // 应用密钥
	Timeout           int    `toml:"timeout"`  // 超时时间（秒）
	Enabled           bool   `toml:"enabled"`  // 是否启用
	CookiesDecryptKey string `toml:"cookies_decrypt_key"` // Cookies 解密密钥
}

// PaymentConfig 支付配置
type PaymentConfig struct {
	Enabled   bool   `toml:"enabled"`    // 是否启用支付功能
	BaseURL   string `toml:"base_url"`   // 支付服务地址
	AppID     string `toml:"app_id"`     // 应用ID
	AppSecret string `toml:"app_secret"` // 应用密钥
	PlansFile string `toml:"plans_file"` // 套餐配置文件路径（可选）
}

// AnalyticsConfig Analytics 数据统计配置
type AnalyticsConfig struct {
	Enabled     bool   `toml:"enabled"`      // 是否启用数据统计
	ServerURL   string `toml:"server_url"`   // Analytics 服务器地址
	ProductName string `toml:"product_name"` // 产品名称（用于区分不同应用）
	Debug       bool   `toml:"debug"`        // 是否启用调试模式
}

// UpdaterConfig 自动更新配置
type UpdaterConfig struct {
	Enabled        bool   `toml:"enabled"`         // 是否启用更新检查
	AutoUpdate     bool   `toml:"auto_update"`     // 是否自动更新
	CheckInterval  int    `toml:"check_interval"`  // 检查更新间隔（小时），0 表示禁用
	UpdateURL      string `toml:"update_url"`      // 自定义更新 URL（可选）
	CurrentVersion string `toml:"current_version"` // 当前版本号（可选，默认使用编译时版本）
}

// TTSConfig TTS语音合成配置
type TTSConfig struct {
	BaseURL   string `toml:"base_url"`   // TTS服务地址
	AppID     string `toml:"app_id"`     // 应用ID
	AppSecret string `toml:"app_secret"` // 应用密钥
}

// WorkflowConfig 视频处理工作流配置
type WorkflowConfig struct {
	DownloadDir  string `toml:"download_dir"`  // 视频下载目录
	YtDlpPath    string `toml:"ytdlp_path"`    // yt-dlp 可执行文件路径
	FFmpegPath   string `toml:"ffmpeg_path"`   // ffmpeg 可执行文件路径
	CookiesFile  string `toml:"cookies_file"`  // cookies 文件路径（可选）
	ProxyURL     string `toml:"proxy_url"`     // 代理地址（可选）
	SpeechKey    string `toml:"speech_key"`    // 微软语音服务密钥
	SpeechRegion string `toml:"speech_region"` // 微软语音服务区域
	
	// LLM翻译配置
	LLMTranslationEnabled     bool   `toml:"llm_translation_enabled"`      // 是否启用LLM批量翻译（替代微软翻译）
	LLMTranslationBatchSize   int    `toml:"llm_translation_batch_size"`   // 批量翻译每批句子数（默认25）
	LLMTranslationMaxWorkers  int    `toml:"llm_translation_max_workers"`  // 并发工作者数量（默认3）
	LLMTranslationContextSize int    `toml:"llm_translation_context_size"` // 上下文窗口大小（默认2）
	LLMTranslationSourceLang  string `toml:"llm_translation_source_lang"`  // 源语言（默认en）
	LLMTranslationTargetLang  string `toml:"llm_translation_target_lang"`  // 目标语言（默认zh-Hans）
	
	// TTS配置
	TTSEnabled bool `toml:"tts_enabled"` // 是否启用字幕音频合成
}

// BillingConfig 计费配置
type BillingConfig struct {
	Enabled                    bool    `toml:"enabled"`                       // 是否启用计费功能
	TranscribeCreditsPerMinute int64   `toml:"transcribe_credits_per_minute"` // 转录：积分/分钟
	TranslateCreditsPerChar    float64 `toml:"translate_credits_per_char"`    // 翻译：积分/字符
	TTSCreditsPerChar          float64 `toml:"tts_credits_per_char"`          // TTS：积分/字符
	DownloadCreditsPerVideo    int64   `toml:"download_credits_per_video"`    // 下载：积分/视频

	// 实际成本（美元/单位，用于成本跟踪）
	TranscribeCostPerMinute float64 `toml:"transcribe_cost_per_minute"`
	TranslateCostPerChar    float64 `toml:"translate_cost_per_char"`
	TTSCostPerChar          float64 `toml:"tts_cost_per_char"`
	DownloadCostPerVideo    float64 `toml:"download_cost_per_video"`

	// 默认配额设置
	DefaultTotalCredits    int64 `toml:"default_total_credits"`    // 新用户默认总积分
	DefaultTranscribeQuota int64 `toml:"default_transcribe_quota"` // 新用户默认转录配额（分钟）
	DefaultTranslateQuota  int64 `toml:"default_translate_quota"`  // 新用户默认翻译配额（字符）
	DefaultTTSQuota        int64 `toml:"default_tts_quota"`        // 新用户默认TTS配额（字符）
	DefaultDownloadQuota   int64 `toml:"default_download_quota"`   // 新用户默认下载配额（次数）
}

// GetDSN returns driver DSN for the configured DB type.
func (c DatabaseConfig) GetDSN() string {
	switch c.Type {
	case "postgres", "postgresql":
		sslmode := c.SSLMode
		if sslmode == "" {
			sslmode = "disable"
		}
		tz := c.Timezone
		if tz == "" {
			tz = "UTC"
		}
		return fmt.Sprintf(
			"host=%s user=%s password=%s dbname=%s port=%d sslmode=%s TimeZone=%s",
			c.Host, c.User, c.Password, c.DBName, c.Port, sslmode, tz,
		)
	case "mysql":
		tz := c.Timezone
		if tz == "" {
			tz = "UTC"
		}
		tz = url.QueryEscape(tz)
		return fmt.Sprintf(
			"%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=%s",
			c.User, c.Password, c.Host, c.Port, c.DBName, tz,
		)
	default:
		return ""
	}
}

// NewDefaultConfig returns a new AppConfig with default values.
func NewDefaultConfig() *AppConfig {
	return &AppConfig{
		Debug: false,
		Server: ServerConfig{
			Host:       "0.0.0.0",
			Port:       8080,
			StaticDir:  "./downloads",
			StaticPath: "/static",
		},
		Database: DatabaseConfig{
			Type:        "mysql",
			Host:        "127.0.0.1",
			Port:        3306,
			User:        "root",
			Password:    "",
			DBName:      "ytb2bili",
			SSLMode:     "disable",
			Timezone:    "UTC",
			Path:        "agentic.db",
			TablePrefix: "",
			AutoMigrate: true,
		},
		TikHub: TikHubConfig{
			APIKey:  "",
			BaseURL: "https://api.tikhub.io",
		},
		Firebase: FirebaseConfig{
			Enabled:         false,
			CredentialsPath: "",
			ProjectID:       "",
		},
		Product: AppAuthConfig{
			Enabled:           false,
			BaseURL:           "",
			AppID:             "",
			AppSecret:         "",
			Timeout:           30,
			CookiesDecryptKey: "default_key_please_change_it_32",
		},
		Payment: PaymentConfig{
			Enabled:   false,
			BaseURL:   "https://api.vtranslink.com/pay",
			AppID:     "",
			AppSecret: "",
			PlansFile: "./configs/plans.json",
		},
		Analytics: AnalyticsConfig{
			Enabled:     true,
			ServerURL:   "https://api.vtranslink.com/analysis",
			ProductName: "ytb2bili",
			Debug:       false,
		},
		Updater: UpdaterConfig{
			Enabled:        true,
			AutoUpdate:     false,
			CheckInterval:  24,
			UpdateURL:      "",
			CurrentVersion: "",
		},
		Workflow: WorkflowConfig{
			DownloadDir:               "./downloads",
			YtDlpPath:                 "yt-dlp",
			FFmpegPath:                "ffmpeg",
			CookiesFile:               "",
			ProxyURL:                  "",
			SpeechKey:                 "",
			SpeechRegion:              "",
			LLMTranslationEnabled:     false,
			LLMTranslationBatchSize:   25,
			LLMTranslationMaxWorkers:  3,
			LLMTranslationContextSize: 2,
			LLMTranslationSourceLang:  "en",
			LLMTranslationTargetLang:  "zh-Hans",
			TTSEnabled:                false,
		},
		TTS: TTSConfig{
			BaseURL:   "",
			AppID:     "",
			AppSecret: "",
		},
		Billing: BillingConfig{
			Enabled:                    false,
			TranscribeCreditsPerMinute: 10,
			TranslateCreditsPerChar:    0.01,
			TTSCreditsPerChar:          0.01,
			DownloadCreditsPerVideo:    50,
			TranscribeCostPerMinute:    0.006,
			TranslateCostPerChar:       0.00001,
			TTSCostPerChar:             0.00001,
			DownloadCostPerVideo:       0.01,
			DefaultTotalCredits:        1000,
			DefaultTranscribeQuota:     100,
			DefaultTranslateQuota:      100000,
			DefaultTTSQuota:            10000,
			DefaultDownloadQuota:       20,
		},
	}
}

// LoadConfig loads AppConfig from TOML file.
func LoadConfig(configFile string) (*AppConfig, error) {
	var config *AppConfig
	_, err := os.Stat(configFile)
	if err != nil {
		log.Printf("配置文件不存在，创建默认配置: %s", configFile)
		config = NewDefaultConfig()
		config.Path = configFile
		// save config
		err := SaveConfig(config)
		if err != nil {
			return nil, err
		}
		return config, nil
	}
	
	_, err = toml.DecodeFile(configFile, &config)
	if err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}
	
	config.Path = configFile
	return config, nil
}

// SaveConfig saves AppConfig to TOML file.
func SaveConfig(config *AppConfig) error {
	buf := new(bytes.Buffer)
	encoder := toml.NewEncoder(buf)
	if err := encoder.Encode(&config); err != nil {
		return fmt.Errorf("编码配置失败: %w", err)
	}
	
	return os.WriteFile(config.Path, buf.Bytes(), 0644)
}
