package service

import (
	"github.com/difyz9/go_fx_template/internal/core"
	"github.com/difyz9/go_fx_template/pkg/store/model"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// UserService 用户服务
// 展示如何使用 GORM 进行数据库操作
type UserService struct {
	server *core.AppServer
	db     *gorm.DB
	logger *zap.SugaredLogger
}

// NewUserService 创建用户服务
// 使用依赖注入获取 AppServer
func NewUserService(server *core.AppServer) *UserService {
	return &UserService{
		server: server,
		db:     server.DB,
		logger: server.Logger,
	}
}

// CreateUser 创建用户
func (s *UserService) CreateUser(user *model.User) error {
	return s.db.Create(user).Error
}

// GetUserByID 根据ID获取用户
func (s *UserService) GetUserByID(id uint) (*model.User, error) {
	var user model.User
	err := s.db.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByUsername 根据用户名获取用户
func (s *UserService) GetUserByUsername(username string) (*model.User, error) {
	var user model.User
	err := s.db.Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateUser 更新用户
func (s *UserService) UpdateUser(user *model.User) error {
	return s.db.Save(user).Error
}

// DeleteUser 删除用户
func (s *UserService) DeleteUser(id uint) error {
	return s.db.Delete(&model.User{}, id).Error
}

// GetUsers 获取用户列表（分页）
func (s *UserService) GetUsers(page, limit int) ([]model.User, int64, error) {
	var users []model.User
	var total int64

	offset := (page - 1) * limit

	// 获取总数
	err := s.db.Model(&model.User{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// 获取分页数据
	err = s.db.Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&users).Error

	return users, total, err
}
