package services

import (
	"go.uber.org/fx"
)

// Module 提供所有服务的依赖注入模块
var Module = fx.Module("services",
	// Services will be added here
	// fx.Provide(
	// 	NewPaymentService,
	// ),
)
