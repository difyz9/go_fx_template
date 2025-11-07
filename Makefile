.PHONY: run build test clean swagger docker-up docker-down help

# 运行项目
run:
	go run main.go

# 编译项目
build:
	go build -o bin/app main.go

# 运行测试
test:
	go test -v ./...

# 生成 Swagger 文档
swagger:
	swag init

# 格式化代码
fmt:
	go fmt ./...

# 代码检查
lint:
	golangci-lint run

# 清理编译文件
clean:
	rm -rf bin/
	rm -rf docs/

# 启动 Docker 服务
docker-up:
	docker-compose up -d

# 停止 Docker 服务
docker-down:
	docker-compose down

# 安装依赖
deps:
	go mod tidy
	go mod download

# 帮助信息
help:
	@echo "可用命令:"
	@echo "  make run         - 运行项目"
	@echo "  make build       - 编译项目"
	@echo "  make test        - 运行测试"
	@echo "  make swagger     - 生成 Swagger 文档"
	@echo "  make fmt         - 格式化代码"
	@echo "  make lint        - 代码检查"
	@echo "  make clean       - 清理编译文件"
	@echo "  make docker-up   - 启动 Docker 服务"
	@echo "  make docker-down - 停止 Docker 服务"
	@echo "  make deps        - 安装依赖"
