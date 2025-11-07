# Go Web API 项目模板

[![Go Version](https://img.shields.io/badge/Go-1.24+-00ADD8?style=flat&logo=go)](https://golang.org)
[![Gin Framework](https://img.shields.io/badge/Gin-v1.11-00ADD8?style=flat)](https://github.com/gin-gonic/gin)
[![GORM](https://img.shields.io/badge/GORM-v1.31-00ADD8?style=flat)](https://gorm.io/)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

基于 **Uber Fx + Gin + GORM + PostgreSQL + Redis** 的现代化 Go Web API 项目脚手架模板。

## ✨ 特性

- 🚀 **Uber Fx** - 强大的依赖注入框架，优雅管理应用生命周期
- 🌐 **Gin** - 高性能 HTTP Web 框架
- 💾 **GORM** - 功能丰富的 ORM 库，支持自动迁移
- 🗄️ **PostgreSQL** - 生产级关系型数据库
- ⚡ **Redis** - 高性能缓存和会话存储
- 📝 **Zap** - 高性能结构化日志
- 📚 **Swagger** - 自动生成 API 文档
- 🐳 **Docker** - 容器化部署支持
- 🔧 **TOML** - 简洁的配置文件格式

## 📁 项目结构

```
github.com/difyz9/go_fx_template/
├── config.toml                 # 配置文件
├── main.go                     # 应用入口点
├── docker-compose.yml          # Docker 编排配置
├── Dockerfile                  # Docker 镜像构建
├── Makefile                    # 常用命令快捷方式
│
├── docs/                       # Swagger 文档（自动生成）
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
│
├── internal/                   # 内部业务逻辑（私有代码）
│   ├── core/                   # 核心组件
│   │   ├── app_server.go       # Gin 服务器封装
│   │   ├── config.go           # 配置加载器
│   │   └── types/              # 核心类型定义
│   │       └── config.go
│   │
│   ├── handler/                # HTTP 请求处理层
│   │   ├── base_handler.go     # 基础 Handler（统一响应）
│   │   └── user_handler.go     # 用户 Handler 示例
│   │
│   └── service/                # 业务逻辑层
│       └── user_service.go     # 用户 Service 示例
│
├── pkg/                        # 公共库（可被外部引用）
│   ├── logger/                 # 日志工具
│   │   └── logger.go
│   │
│   └── store/                  # 数据存储
│       ├── database.go         # PostgreSQL 连接
│       ├── redis.go            # Redis 连接
│       ├── migrate.go          # 数据库迁移
│       └── model/              # 数据模型
│           └── models.go       # 模型定义（User 示例）
│
└── utils/                      # 工具函数
    ├── response.go             # 统一响应格式
    ├── jwt.go                  # JWT 工具
    └── utils.go                # 通用工具
```

## 🎯 核心架构

### 分层架构

```
┌─────────────────────────────────────────┐
│           HTTP Requests                 │
└─────────────────┬───────────────────────┘
                  │
┌─────────────────▼───────────────────────┐
│         Handler Layer                   │  ◄── HTTP 请求处理
│  (user_handler.go)                      │      参数验证、响应封装
└─────────────────┬───────────────────────┘
                  │
┌─────────────────▼───────────────────────┐
│         Service Layer                   │  ◄── 业务逻辑处理
│  (user_service.go)                      │      事务管理
└─────────────────┬───────────────────────┘
                  │
┌─────────────────▼───────────────────────┐
│         Model/Store Layer               │  ◄── 数据访问
│  (models.go + GORM)                     │      数据库操作
└─────────────────────────────────────────┘
```

### Fx 依赖注入流程

```go
fx.New(
    // 1. 提供依赖
    fx.Provide(
        LoadConfig,           // 配置
        logger.NewLogger,     // 日志
        store.NewDatabase,    // 数据库
        core.NewServer,       // Gin 服务器
        service.NewUserService,   // 业务服务
        handler.NewUserHandler,   // HTTP 处理器
    ),
    
    // 2. 执行初始化
    fx.Invoke(
        store.MigrateDatabase,    // 数据库迁移
        registerRoutes,           // 注册路由
    ),
    
    // 3. 生命周期管理
    fx.Invoke(startServer),       // 启动服务器
)
```

## 🚀 快速开始

### 前置要求

- Go 1.21 或更高版本
- Docker & Docker Compose
- Make（可选，用于快捷命令）

### 1️⃣ 克隆项目

```bash
git clone <your-repo-url>
cd github.com/difyz9/go_fx_template
```

### 2️⃣ 启动依赖服务

使用 Docker Compose 启动 PostgreSQL 和 Redis：

```bash
docker-compose up -d
```

服务信息：
- PostgreSQL: `localhost:5432`
- Redis: `localhost:6380`

### 3️⃣ 配置项目

编辑 `config.toml` 文件：

```toml
listen = ":8080"
environment = "development"
debug = true

[database]
  type = "postgres"
  host = "localhost"
  port = 5432
  username = "postgres"
  password = "your-password"
  database = "crypto_wallet"

[redis]
  host = "localhost"
  port = 6379
  password = ""

[auth]
  jwt_secret = "your-secret-key"
  jwt_expiration = 24
```

### 4️⃣ 安装依赖

```bash
go mod tidy
```

### 5️⃣ 生成 Swagger 文档

```bash
# 安装 swag CLI（首次运行）
go install github.com/swaggo/swag/cmd/swag@latest

# 生成文档
swag init
```

### 6️⃣ 运行项目

```bash
# 方式 1: 直接运行
go run main.go

# 方式 2: 使用 Make
make run

# 方式 3: 编译后运行
make build
./bin/app
```

### 7️⃣ 访问服务

- 健康检查: http://localhost:8080/health
- API 文档: http://localhost:8080/swagger/index.html
- 用户列表: http://localhost:8080/api/users

## 📝 API 示例

### 健康检查

```bash
curl http://localhost:8080/health
```

响应：
```json
{
  "status": "ok",
  "message": "API is running",
  "time": "2025-11-07T14:30:00+08:00"
}
```

### 创建用户

```bash
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john_doe",
    "email": "john@example.com",
    "password": "password123"
  }'
```

### 获取用户列表

```bash
curl "http://localhost:8080/api/users?page=1&limit=10"
```

### 获取单个用户

```bash
curl http://localhost:8080/api/users/1
```

### 更新用户

```bash
curl -X PUT http://localhost:8080/api/users/1 \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john_updated",
    "email": "john.new@example.com"
  }'
```

### 删除用户

```bash
curl -X DELETE http://localhost:8080/api/users/1
```

## 🔧 开发指南

### 添加新的业务模块

以添加 `Product`（产品）模块为例：

#### 1. 定义数据模型

在 `pkg/store/model/models.go` 中添加：

```go
type Product struct {
    BaseModel
    Name        string  `gorm:"size:100;not null" json:"name"`
    Description string  `gorm:"type:text" json:"description"`
    Price       float64 `gorm:"not null" json:"price"`
    Stock       int     `gorm:"default:0" json:"stock"`
}
```

#### 2. 更新数据库迁移

在 `pkg/store/migrate.go` 中添加：

```go
func MigrateDatabase(db *gorm.DB) error {
    return db.AutoMigrate(
        &model.User{},
        &model.Product{}, // 新增
    )
}
```

#### 3. 创建 Service 层

创建 `internal/service/product_service.go`：

```go
package service

import (
    "github.com/difyz9/go_fx_template/internal/core"
    "github.com/difyz9/go_fx_template/pkg/store/model"
    "go.uber.org/zap"
    "gorm.io/gorm"
)

type ProductService struct {
    db     *gorm.DB
    logger *zap.SugaredLogger
}

func NewProductService(server *core.AppServer) *ProductService {
    return &ProductService{
        db:     server.DB,
        logger: server.Logger,
    }
}

func (s *ProductService) CreateProduct(product *model.Product) error {
    return s.db.Create(product).Error
}

func (s *ProductService) GetProductByID(id uint) (*model.Product, error) {
    var product model.Product
    err := s.db.First(&product, id).Error
    return &product, err
}

// ... 其他 CRUD 方法
```

#### 4. 创建 Handler 层

创建 `internal/handler/product_handler.go`：

```go
package handler

import (
    "github.com/difyz9/go_fx_template/internal/core"
    "github.com/difyz9/go_fx_template/internal/service"
    "github.com/difyz9/go_fx_template/pkg/store/model"
    "net/http"
    "strconv"
    
    "github.com/gin-gonic/gin"
    "go.uber.org/fx"
    "go.uber.org/zap"
)

type ProductHandlerParams struct {
    fx.In
    ProductService *service.ProductService
    Logger         *zap.SugaredLogger
}

type ProductHandler struct {
    *BaseHandler
    productService *service.ProductService
}

func NewProductHandler(params ProductHandlerParams) *ProductHandler {
    return &ProductHandler{
        BaseHandler:    &BaseHandler{Logger: params.Logger},
        productService: params.ProductService,
    }
}

// @Summary 创建产品
// @Tags 产品
// @Accept json
// @Produce json
// @Param product body model.Product true "产品信息"
// @Success 200 {object} utils.APIResponse
// @Router /api/products [post]
func (h *ProductHandler) CreateProduct(c *gin.Context) {
    var product model.Product
    if err := c.ShouldBindJSON(&product); err != nil {
        h.ErrorResponse(c, http.StatusBadRequest, "参数错误", err.Error())
        return
    }
    
    if err := h.productService.CreateProduct(&product); err != nil {
        h.ErrorResponse(c, http.StatusInternalServerError, "创建失败", err.Error())
        return
    }
    
    h.SuccessResponse(c, "创建成功", product)
}

func (h *ProductHandler) RegisterRoutes(server *core.AppServer) {
    api := server.Engine.Group("/api/products")
    {
        api.POST("", h.CreateProduct)
        api.GET("/:id", h.GetProduct)
        api.PUT("/:id", h.UpdateProduct)
        api.DELETE("/:id", h.DeleteProduct)
        api.GET("", h.ListProducts)
    }
}
```

#### 5. 注册到 main.go

在 `main.go` 中添加：

```go
app := fx.New(
    // ... 其他 Provide
    
    // Service 层
    fx.Provide(service.NewUserService),
    fx.Provide(service.NewProductService),    // 新增
    
    // Handler 层
    fx.Provide(handler.NewUserHandler),
    fx.Provide(handler.NewProductHandler),    // 新增
    
    // ... 其他配置
    
    // 注册路由
    fx.Invoke(func(server *core.AppServer, 
                   userHandler *handler.UserHandler,
                   productHandler *handler.ProductHandler) {  // 新增
        userHandler.RegisterRoutes(server)
        productHandler.RegisterRoutes(server)   // 新增
    }),
)
```

#### 6. 重新生成 Swagger 文档

```bash
swag init
```

### Makefile 命令

```bash
make run          # 运行项目
make build        # 编译项目
make test         # 运行测试
make swagger      # 生成 Swagger 文档
make fmt          # 格式化代码
make clean        # 清理编译文件
make docker-up    # 启动 Docker 服务
make docker-down  # 停止 Docker 服务
make deps         # 安装依赖
make help         # 查看帮助
```

## 🐳 Docker 部署

### 构建镜像

```bash
docker build -t myapp:latest .
```

### 运行容器

```bash
docker run -d \
  --name myapp \
  -p 8080:8080 \
  -v $(pwd)/config.toml:/root/config.toml \
  -e CONFIG_FILE=/root/config.toml \
  myapp:latest
```

### 使用 Docker Compose

```bash
# 启动所有服务（包括 PostgreSQL 和 Redis）
docker-compose up -d

# 查看日志
docker-compose logs -f

# 停止服务
docker-compose down
```

## 📚 技术栈详解

### Uber Fx

优势：
- ✅ 自动依赖注入，减少样板代码
- ✅ 生命周期管理（OnStart/OnStop）
- ✅ 便于测试和模块化
- ✅ 可视化依赖图

示例：
```go
fx.Provide(NewDatabase)  // 提供依赖
fx.Invoke(UseDatabase)   // 使用依赖
```

### GORM

特性：
- 自动迁移
- 关联加载
- 钩子函数
- 事务支持
- 软删除

示例：
```go
db.AutoMigrate(&User{})
db.Create(&user)
db.Preload("Profile").Find(&users)
```

### Zap Logger

特性：
- 高性能
- 结构化日志
- 日志分级
- 文件轮转

示例：
```go
logger.Info("User created", zap.String("username", "john"))
logger.Error("Failed to connect", zap.Error(err))
```

## 🔒 最佳实践

### 1. 配置管理

- ✅ 使用环境变量覆盖配置
- ✅ 敏感信息使用密钥管理服务
- ✅ 不同环境使用不同配置文件

### 2. 错误处理

- ✅ 使用统一的错误响应格式
- ✅ 记录详细的错误日志
- ✅ 区分业务错误和系统错误

### 3. 数据库操作

- ✅ 使用事务确保数据一致性
- ✅ 添加适当的索引
- ✅ 使用连接池管理连接

### 4. API 设计

- ✅ RESTful 风格
- ✅ 版本控制
- ✅ 统一的响应格式
- ✅ 完善的 Swagger 文档

### 5. 安全性

- ✅ 使用 JWT 进行身份验证
- ✅ 参数验证和清洗
- ✅ CORS 配置
- ✅ Rate Limiting

## 📖 相关文档

- [Uber Fx 文档](https://uber-go.github.io/fx/)
- [Gin 框架文档](https://gin-gonic.com/docs/)
- [GORM 文档](https://gorm.io/docs/)
- [Swagger 注解](https://github.com/swaggo/swag#declarative-comments-format)
- [Zap 文档](https://pkg.go.dev/go.uber.org/zap)

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

## 📄 License

MIT License

---

**Happy Coding! 🚀**
