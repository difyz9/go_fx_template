package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/zolagz/ytb2bili/docs" // Swagger docs
	"github.com/zolagz/ytb2bili/internal/bootstrap"
)

// @title           YouTube to Bilibili API
// @version         1.0
// @description     API for downloading YouTube videos and uploading to Bilibili with AI-powered processing
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      43.160.253.168:5688
// @BasePath  /api

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

func main() {
	// 创建应用（配置会自动加载）
	app := bootstrap.NewApp()

	// 创建信号通道用于捕获 Ctrl+C
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)

	// 启动应用
	if err := app.Start(context.Background()); err != nil {
		log.Fatalf("❌ 应用启动失败: %v\n", err)
	}

	log.Println("✅ 应用启动成功，按 Ctrl+C 停止...")

	// 等待终止信号
	<-sigChan
	log.Println("\n🛑 收到终止信号，正在优雅关闭...")

	// 创建带超时的 context (15秒)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// 停止应用
	if err := app.Stop(ctx); err != nil {
		log.Printf("❌ 应用关闭出错: %v\n", err)
		os.Exit(1)
	}

	log.Println("✅ 应用已成功关闭")
}

//
//yt-dlp: /usr/local/bin/yt-dlp
//ffmpeg: /usr/bin/ffmpeg