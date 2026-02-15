package service

import (
	"go.uber.org/fx"
)

// Module 提供所有服务的依赖注入模块
var Module = fx.Module("service",
	// Services will be added here
	// fx.Provide(
	// 	NewPaymentService,
	// ),
)
