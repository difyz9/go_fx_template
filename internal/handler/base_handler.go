package handler

import (
	"net/http"

	"github.com/difyz9/go_fx_template/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// BaseHandler 基础处理器
type BaseHandler struct {
	Logger *zap.SugaredLogger
}

// SuccessResponse 成功响应
func (h *BaseHandler) SuccessResponse(c *gin.Context, message string, data interface{}) {
	response := utils.APIResponse{
		Code:    0,
		Message: message,
		Data:    data,
	}
	c.JSON(http.StatusOK, response)
}

// ErrorResponse 错误响应
func (h *BaseHandler) ErrorResponse(c *gin.Context, statusCode int, message string, details interface{}) {
	response := utils.APIResponse{
		Code:    statusCode,
		Message: message,
		Data:    details,
	}
	c.JSON(statusCode, response)
}

// PaginationResponse 分页响应
func (h *BaseHandler) PaginationResponse(c *gin.Context, message string, data interface{}, page, limit int, total int64) {
	response := utils.APIResponse{
		Code:    0,
		Message: message,
		Data: utils.PaginationResponse{
			Data:       data,
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: (total + int64(limit) - 1) / int64(limit),
		},
	}
	c.JSON(http.StatusOK, response)
}