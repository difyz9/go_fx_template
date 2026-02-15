package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/zolagz/ytb2bili/internal/config"
	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

// AppServer 应用服务器，统一管理 Gin Engine 和配置
type AppServer struct {
	Config *config.AppConfig
	Engine *gin.Engine
	logger *zap.Logger
}

var Module = fx.Module("server",
	fx.Provide(NewAppServer),
	fx.Provide(NewHTTPServer),
	fx.Invoke(Start),
)

// NewAppServer 创建应用服务器实例
func NewAppServer(cfg *config.AppConfig, logger *zap.Logger) *AppServer {
	// 设置 Gin 运行模式
	if cfg.Debug {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	server := &AppServer{
		Config: cfg,
		Engine: gin.New(),
		logger: logger,
	}

	// 初始化中间件
	server.initMiddlewares()

	return server
}

// initMiddlewares 初始化所有中间件
func (s *AppServer) initMiddlewares() {
	// 基础中间件
	s.Engine.Use(gin.Recovery())
	
	// CORS 跨域中间件
	s.Engine.Use(corsMiddleware())
	
	// 静态文件服务
	if s.Config.Server.StaticDir != "" {
		s.Engine.Static(s.Config.Server.StaticPath, s.Config.Server.StaticDir)
		s.logger.Info("static file server enabled",
			zap.String("path", s.Config.Server.StaticPath),
			zap.String("dir", s.Config.Server.StaticDir))
	}
}

// corsMiddleware CORS 跨域中间件
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method
		origin := c.Request.Header.Get("Origin")

		// 动态设置允许的请求源
		if origin != "" {
			c.Header("Access-Control-Allow-Origin", origin)
		} else {
			c.Header("Access-Control-Allow-Origin", "*")
		}

		// 允许的 HTTP 方法
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		
		// 允许的请求头
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization, X-App-Id, X-Timestamp, X-Nonce, X-Sign")
		
		// 允许浏览器解析的响应头
		c.Header("Access-Control-Expose-Headers", "Content-Length, Content-Type")
		
		// 预检请求缓存时间（12小时）
		c.Header("Access-Control-Max-Age", "43200")
		
		// 允许携带认证信息（cookies）
		c.Header("Access-Control-Allow-Credentials", "true")

		// 处理 OPTIONS 预检请求
		if method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// NewHTTPServer 创建 HTTP 服务器实例
func NewHTTPServer(cfg *config.AppConfig, server *AppServer) *http.Server {
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	
	return &http.Server{
		Addr:              addr,
		Handler:           server.Engine,
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20, // 1MB
	}
}

// Start 启动 HTTP 服务器
func Start(lc fx.Lifecycle, srv *http.Server, logger *zap.Logger) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			logger.Info("🚀 HTTP server starting", zap.String("addr", srv.Addr))
			
			go func() {
				if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
					logger.Error("❌ HTTP server error", zap.Error(err))
				}
			}()
			
			return nil
		},
		OnStop: func(ctx context.Context) error {
			logger.Info("🛑 HTTP server stopping")
			
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			
			return srv.Shutdown(shutdownCtx)
		},
	})
}
