package main

import (
	"context"
	core2 "github.com/difyz9/go_fx_template/internal/core"
	"github.com/difyz9/go_fx_template/internal/core/types"
	handler2 "github.com/difyz9/go_fx_template/internal/handler"
	service2 "github.com/difyz9/go_fx_template/internal/service"
	"github.com/difyz9/go_fx_template/pkg/logger"
	store2 "github.com/difyz9/go_fx_template/pkg/store"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"gorm.io/gorm"

	_ "github.com/difyz9/go_fx_template/docs" // Swagger docs
)

// @title Go Web API Template
// @version 1.0
// @description 这是一个基于 Fx + Gin + GORM + PostgreSQL + Redis 的 Go Web API 项目模板
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.example.com/support
// @contact.email support@example.com

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization

func main() {
	// 获取配置文件路径
	configFile := os.Getenv("CONFIG_FILE")
	if configFile == "" {
		configFile = "config.toml"
	}

	// 获取调试模式
	debug, _ := strconv.ParseBool(os.Getenv("DEBUG"))

	app := fx.New(
		// ==================== 核心模块 ====================
		// 配置模块
		fx.Provide(func() (*types.AppConfig, error) {
			config, err := core2.LoadConfig(configFile)
			if err != nil {
				return nil, err
			}
			// 环境变量覆盖
			if debug {
				config.Debug = true
			}
			return config, nil
		}),

		// 日志模块
		fx.Provide(func(config *types.AppConfig) (*zap.SugaredLogger, error) {
			return logger.NewLogger(config.Debug)
		}),

		// 数据库模块
		fx.Provide(store2.NewDatabase),
		fx.Provide(store2.NewRedis),

		// 应用服务器
		fx.Provide(core2.NewServer),

		// ==================== 业务模块 ====================
		// Service 层
		fx.Provide(service2.NewUserService),

		// Handler 层
		fx.Provide(handler2.NewUserHandler),

		// ==================== 初始化 ====================
		// 数据库迁移
		fx.Invoke(func(db *gorm.DB, logger *zap.SugaredLogger) error {
			logger.Info("Running database migrations...")
			return store2.MigrateDatabase(db)
		}),

		// 初始化路由
		fx.Invoke(func(server *core2.AppServer) {
			// 健康检查
			server.Engine.GET("/health", func(c *gin.Context) {
				c.JSON(200, gin.H{
					"status":  "ok",
					"message": "API is running",
					"time":    time.Now().Format(time.RFC3339),
				})
			})

			// Swagger文档
			server.Engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
		}),

		// 注册业务路由
		fx.Invoke(func(server *core2.AppServer, userHandler *handler2.UserHandler) {
			userHandler.RegisterRoutes(server)
		}),

		// ==================== 启动服务 ====================
		fx.Invoke(func(lifecycle fx.Lifecycle, server *core2.AppServer, logger *zap.SugaredLogger) {
			lifecycle.Append(fx.Hook{
				OnStart: func(ctx context.Context) error {
					logger.Info("Application starting...")
					go func() {
						if err := server.Run(); err != nil {
							logger.Fatalf("Failed to start server: %v", err)
						}
					}()
					return nil
				},
				OnStop: func(ctx context.Context) error {
					logger.Info("Application stopping...")
					return server.Shutdown(ctx)
				},
			})
		}),
	)

	// 启动应用
	go func() {
		if err := app.Start(context.Background()); err != nil {
			panic(err)
		}
	}()

	// 等待退出信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	// 优雅关闭
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := app.Stop(ctx); err != nil {
		panic(err)
	}
}
