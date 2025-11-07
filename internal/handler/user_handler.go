package handler

import (
	"github.com/difyz9/go_fx_template/internal/core"
	"github.com/difyz9/go_fx_template/internal/service"
	"github.com/difyz9/go_fx_template/pkg/store/model"
	"github.com/difyz9/go_fx_template/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

// UserHandlerParams 用户处理器依赖参数
type UserHandlerParams struct {
	fx.In
	UserService *service.UserService
	Logger      *zap.SugaredLogger
}

// UserHandler 用户处理器
type UserHandler struct {
	*BaseHandler
	userService *service.UserService
}

// NewUserHandler 创建用户处理器
// 使用 fx.In 实现依赖注入
func NewUserHandler(params UserHandlerParams) *UserHandler {
	return &UserHandler{
		BaseHandler: &BaseHandler{Logger: params.Logger},
		userService: params.UserService,
	}
}

// CreateUser 创建用户
// @Summary 创建用户
// @Description 创建新用户
// @Tags 用户
// @Accept json
// @Produce json
// @Param user body model.User true "用户信息"
// @Success 200 {object} utils.APIResponse{data=model.User}
// @Failure 400 {object} utils.APIResponse
// @Router /api/users [post]
func (h *UserHandler) CreateUser(c *gin.Context) {
	var user model.User
	if err := c.ShouldBindJSON(&user); err != nil {
		h.ErrorResponse(c, http.StatusBadRequest, "参数错误", err.Error())
		return
	}

	if err := h.userService.CreateUser(&user); err != nil {
		h.ErrorResponse(c, http.StatusInternalServerError, "创建用户失败", err.Error())
		return
	}

	h.SuccessResponse(c, "创建用户成功", user)
}

// GetUser 获取用户信息
// @Summary 获取用户信息
// @Description 根据ID获取用户详细信息
// @Tags 用户
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Success 200 {object} utils.APIResponse{data=model.User}
// @Failure 404 {object} utils.APIResponse
// @Router /api/users/{id} [get]
func (h *UserHandler) GetUser(c *gin.Context) {
	idStr := c.Param("user_id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		h.ErrorResponse(c, http.StatusBadRequest, "参数错误", "无效的用户ID")
		return
	}

	user, err := h.userService.GetUserByID(uint(id))
	if err != nil {
		h.ErrorResponse(c, http.StatusNotFound, "用户不存在", err.Error())
		return
	}

	h.SuccessResponse(c, "获取用户成功", user)
}



// UpdateUser 更新用户信息
// @Summary 更新用户信息
// @Description 更新用户详细信息
// @Tags 用户
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Param user body model.User true "用户信息"
// @Success 200 {object} utils.APIResponse
// @Failure 400 {object} utils.APIResponse
// @Router /api/users/{id} [put]
func (h *UserHandler) UpdateUser(c *gin.Context) {
	idStr := c.Param("user_id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		h.ErrorResponse(c, http.StatusBadRequest, "参数错误", "无效的用户ID")
		return
	}

	var user model.User
	if err := c.ShouldBindJSON(&user); err != nil {
		h.ErrorResponse(c, http.StatusBadRequest, "参数错误", err.Error())
		return
	}

	user.ID = uint(id)
	if err := h.userService.UpdateUser(&user); err != nil {
		h.ErrorResponse(c, http.StatusInternalServerError, "更新用户失败", err.Error())
		return
	}

	h.SuccessResponse(c, "更新用户成功", nil)
}

// DeleteUser 删除用户
// @Summary 删除用户
// @Description 删除指定用户
// @Tags 用户
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Success 200 {object} utils.APIResponse
// @Failure 400 {object} utils.APIResponse
// @Router /api/users/{id} [delete]
func (h *UserHandler) DeleteUser(c *gin.Context) {
	idStr := c.Param("user_id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		h.ErrorResponse(c, http.StatusBadRequest, "参数错误", "无效的用户ID")
		return
	}

	if err := h.userService.DeleteUser(uint(id)); err != nil {
		h.ErrorResponse(c, http.StatusInternalServerError, "删除用户失败", err.Error())
		return
	}

	h.SuccessResponse(c, "删除用户成功", nil)
}

// ListUsers 获取用户列表
// @Summary 获取用户列表
// @Description 分页获取用户列表
// @Tags 用户
// @Accept json
// @Produce json
// @Param page query int false "页码" default(1)
// @Param limit query int false "每页数量" default(10)
// @Success 200 {object} utils.APIResponse{data=utils.PaginationResponse}
// @Router /api/users [get]
func (h *UserHandler) ListUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	users, total, err := h.userService.GetUsers(page, limit)
	if err != nil {
		h.ErrorResponse(c, http.StatusInternalServerError, "获取用户列表失败", err.Error())
		return
	}

	response := utils.PaginationResponse{
		Data:       users,
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: (total + int64(limit) - 1) / int64(limit),
	}

	h.SuccessResponse(c, "获取用户列表成功", response)
}



// RegisterRoutes 注册用户相关路由
func (h *UserHandler) RegisterRoutes(server *core.AppServer) {
	api := server.Engine.Group("/api")

	// 用户管理路由
	users := api.Group("/users")
	{
		users.POST("", h.CreateUser)
		users.GET("", h.ListUsers)
		users.GET("/:user_id", h.GetUser)
		users.PUT("/:user_id", h.UpdateUser)
		users.DELETE("/:user_id", h.DeleteUser)
	}
}
