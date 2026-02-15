package services

import (
	"github.com/zolagz/ytb2bili/internal/config"
	"go.uber.org/zap"
)

// NewProductClientFromConfig 从配置创建商品服务客户端
func NewProductClientFromConfig(cfg *config.AppConfig, logger *zap.Logger) *ProductClient {
	if !cfg.Product.Enabled {
		logger.Info("Product service is disabled")
		return nil
	}

	if cfg.Product.BaseURL == "" {
		logger.Warn("Product service enabled but BASE_URL not configured")
		return nil
	}

	clientConfig := &ProductClientConfig{
		BaseURL:   cfg.Product.BaseURL,
		AppID:     cfg.Product.AppID,
		AppSecret: cfg.Product.AppSecret,
		Timeout:   cfg.Product.Timeout,
	}

	logger.Info("Product service initialized",
		zap.String("base_url", cfg.Product.BaseURL),
		zap.String("app_id", cfg.Product.AppID),
	)

	return NewProductClient(clientConfig)
}
