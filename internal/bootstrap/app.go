package bootstrap

import (
	"context"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/zolagz/ytb2bili/internal/config"
	"github.com/zolagz/ytb2bili/internal/handler"
	"github.com/zolagz/ytb2bili/internal/server"
	"github.com/zolagz/ytb2bili/internal/services"
	"github.com/zolagz/ytb2bili/internal/repository"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

// NewApp wires fx modules and runs the app.
func NewApp() *fx.App {
	return fx.New(
		fx.Provide(zap.NewDevelopment),
		
		// 加载 TOML 配置文件
		fx.Provide(func() *config.AppConfig {
			configFile := os.Getenv("CONFIG_FILE")
			if configFile == "" {
				configFile = "config.toml"
			}
			
			cfg, err := config.LoadConfig(configFile)
			if err != nil {
				log.Fatalf("加载配置文件失败: %v", err)
			}
			
			// 如果是调试模式，保存配置文件（用于生成默认配置）
			debug := os.Getenv("APP_DEBUG") == "true"
			if debug {
				_ = config.SaveConfig(cfg)
			}
			
			log.Printf("📝 已加载配置文件: %s", configFile)
			return cfg
		}),

		//analytics.Module,               // Analytics 数据统计模块
		repository.Module,
		services.Module,                // 业务服务模块（支付等）
		handler.Module,                 // ← 先注册路由
		server.Module,                  // ← 后启动服务器

		fx.Invoke(start),
	)
}


// start logs startup; HTTP server lifecycle is handled in server module.
func start(lc fx.Lifecycle, logger *zap.Logger) {
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			logger.Info("Application started")
			
			// 上报应用启动事件到 analytics 后端
			// if analyticsClient != nil {
			// 	go func() {
			// 		properties := map[string]interface{}{
			// 			"startup_time": time.Now().Unix(),
			// 			"ip_address":   getPublicIP(),
			// 		}
					
			// 		analyticsClient.Track("app_startup", properties)
			// 		logger.Info("应用启动事件已上报")
			// 	}()
			// }

			
			return nil
		},
		OnStop: func(ctx context.Context) error {
			logger.Info("Application stopped")
			
			// 上报应用停止事件到 analytics 后端
			// if analyticsClient != nil {
			// 	analyticsClient.Track("app_shutdown", nil)
			// 	logger.Info("应用停止事件已上报")
			// }
			
			return nil
		},
	})
}

// getPublicIP 获取公网IP地址
func getPublicIP() string {
	// 尝试多个IP查询服务，提高成功率
	services := []string{
		"https://api.ipify.org",
		"https://ifconfig.me/ip",
		"https://icanhazip.com",
	}
	
	client := &http.Client{
		Timeout: 3 * time.Second,
	}
	
	for _, service := range services {
		resp, err := client.Get(service)
		if err != nil {
			continue
		}
		defer resp.Body.Close()
		
		if resp.StatusCode == http.StatusOK {
			body, err := io.ReadAll(resp.Body)
			if err == nil {
				ip := strings.TrimSpace(string(body))
				if ip != "" {
					return ip
				}
			}
		}
	}
	
	return ""
}
