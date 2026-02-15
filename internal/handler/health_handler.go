package handler

import "github.com/gin-gonic/gin"

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// Health godoc
// @Summary      Health check
// @Description  Check if the API service is running
// @Tags         health
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]bool  "ok: true"
// @Router       /health [get]
func (h *HealthHandler) Health(c *gin.Context) {
	c.JSON(200, gin.H{"ok": true})
}

func (h *HealthHandler) RegisterRoutes(r *gin.Engine) {
	r.GET("/health", h.Health)
}
