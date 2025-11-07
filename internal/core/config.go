package core

import (
	"bytes"
	"github.com/difyz9/go_fx_template/internal/core/types"
	"os"

	"github.com/BurntSushi/toml"
)

// NewDefaultConfig 创建默认配置
func NewDefaultConfig() *types.AppConfig {
	return &types.AppConfig{
		Listen:      ":8096",
		Environment: "development",
		Debug:       true,
		Database: types.Database{
			Type:     "postgres",
			Host:     "localhost",
			Port:     5432,
			Username: "postgres",
			Password: "password",
			Database: "crypto_wallet",
			SSLMode:  "disable",
			Timezone: "Asia/Shanghai",
		},
		Redis: types.RedisConfig{
			Host:     "localhost",
			Port:     6379,
			Password: "",
			DB:       0,
		},
		Auth: types.AuthConfig{
			JWTSecret:     "your-jwt-secret-key",
			JWTExpiration: 24,
			SessionSecret: "your-session-secret",
		},
		External: types.External{
			NowNodesAPIKey: "",
		},
	}
}

// LoadConfig 加载配置
func LoadConfig(configFile string) (*types.AppConfig, error) {
	var config *types.AppConfig

	// 检查配置文件是否存在
	_, err := os.Stat(configFile)
	if err != nil {
		// 如果文件不存在，创建默认配置
		config = NewDefaultConfig()
		config.Path = configFile

		// 保存默认配置
		err := SaveConfig(config)
		if err != nil {
			return nil, err
		}

		return config, nil
	}

	// 解码TOML配置文件
	_, err = toml.DecodeFile(configFile, &config)
	if err != nil {
		return nil, err
	}

	config.Path = configFile
	return config, nil
}

// SaveConfig 保存配置
func SaveConfig(config *types.AppConfig) error {
	buf := new(bytes.Buffer)
	encoder := toml.NewEncoder(buf)

	if err := encoder.Encode(&config); err != nil {
		return err
	}

	return os.WriteFile(config.Path, buf.Bytes(), 0644)
}
