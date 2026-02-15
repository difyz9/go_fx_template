package handler

import (
	"github.com/zolagz/ytb2bili/internal/server"
	"go.uber.org/fx"
)

// Module owns HTTP handlers and route registration.
var Module = fx.Module("handler",
	fx.Provide(NewHealthHandler),
	fx.Provide(NewSwaggerHandler),
	


	fx.Invoke(func(s *server.AppServer, h *HealthHandler) {
		h.RegisterRoutes(s.Engine)
	}),

	fx.Invoke(func(s *server.AppServer, h *SwaggerHandler) {
		h.RegisterRoutes(s.Engine)
	}),
	
)
