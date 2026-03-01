.PHONY: help build test run clean docker-build docker-push

# 默认目标
.DEFAULT_GOAL := help

# 变量定义
PROJECT_NAME := smart-credit-card-system
VERSION := 0.1.0
REGISTRY := your-registry.com

# 帮助信息
help: ## 显示帮助信息
	@echo "可用的命令:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

# 开发命令
dev: ## 启动开发环境
	docker-compose -f infra/docker/docker-compose.dev.yml up -d
	sleep 5
	@echo "开发环境已启动"

dev-down: ## 停止开发环境
	docker-compose -f infra/docker/docker-compose.dev.yml down

dev-logs: ## 查看开发环境日志
	docker-compose -f infra/docker/docker-compose.dev.yml logs -f

# 构建命令
build: ## 构建所有服务
	@echo "构建 Go 服务..."
	cd src/customer-service && go build -o ../../bin/customer-service
	cd src/limit-service && go build -o ../../bin/limit-service
	cd src/transaction-service && go build -o ../../bin/transaction-service
	
	@echo "构建 Java 服务..."
	cd src/product-service && ./mvnw clean package -DskipTests
	cd src/risk-service && ./mvnw clean package -DskipTests

docker-build: ## 构建 Docker 镜像
	docker build -t $(PROJECT_NAME)/gateway:$(VERSION) ./src/gateway
	docker build -t $(PROJECT_NAME)/customer-service:$(VERSION) ./src/customer-service
	docker build -t $(PROJECT_NAME)/product-service:$(VERSION) ./src/product-service

# 测试命令
test: ## 运行单元测试
	@echo "运行 Go 单元测试..."
	cd src/customer-service && go test -v ./... -cover

test-integration: ## 运行集成测试
	@echo "运行集成测试..."
	./scripts/test-customer-service.sh

test-coverage: ## 生成测试覆盖率报告
	cd src/customer-service && go test -coverprofile=coverage.out ./...
	cd src/customer-service && go tool cover -html=coverage.out -o coverage.html
	@echo "覆盖率报告: src/customer-service/coverage.html"

db-init: ## 初始化数据库（创建库+迁移+种子）
	@echo "初始化数据库..."
	@mysql -h localhost -u root -proot123 -e "CREATE DATABASE IF NOT EXISTS credit_card CHARACTER SET utf8mb4;" 2>/dev/null || true
	@mysql -h localhost -u root -proot123 credit_card < db/migrations/001_init_schema.sql
	@mysql -h localhost -u root -proot123 credit_card < db/seeds/001_test_data.sql
	@echo "数据库初始化完成"

# 数据库命令
db-migrate: ## 执行数据库迁移
	@echo "执行数据库迁移..."
	# 使用 migrate 工具或 Flyway
	migrate -path db/migrations -database "mysql://root:root123@tcp(localhost:3306)/credit_card" up

db-seed: ## 加载种子数据
	@echo "加载种子数据..."
	mysql -h localhost -u root -proot123 credit_card < scripts/seed.sql

db-reset: ## 重置数据库
	@echo "重置数据库..."
	migrate -path db/migrations -database "mysql://root:root123@tcp(localhost:3306)/credit_card" down
	make db-migrate
	make db-seed

# 运行命令
run: ## 本地运行所有服务
	@echo "启动服务..."
	# 使用 docker-compose 或本地启动
	docker-compose up -d

run-stop: ## 停止所有服务
	docker-compose down

# 代码质量命令
lint: ## 代码检查
	@echo "检查 Go 代码..."
	cd src/customer-service && golint ./...
	cd src/customer-service && go vet ./...
	
	@echo "检查 Java 代码..."
	cd src/product-service && ./mvnw checkstyle:check

fmt: ## 格式化代码
	@echo "格式化 Go 代码..."
	cd src/customer-service && go fmt ./...
	cd src/limit-service && go fmt ./...
	cd src/transaction-service && go fmt ./...

# 部署命令
k8s-deploy: ## 部署到 Kubernetes
	kubectl apply -f infra/k8s/namespace.yaml
	kubectl apply -f infra/k8s/configmap.yaml
	kubectl apply -f infra/k8s/secrets.yaml
	kubectl apply -f infra/k8s/services/
	kubectl apply -f infra/k8s/ingress.yaml

k8s-delete: ## 从 Kubernetes 删除
	kubectl delete -f infra/k8s/ --ignore-not-found=true

# 监控命令
monitor: ## 启动监控栈
	kubectl apply -f infra/k8s/monitoring/

logs: ## 查看服务日志
	docker-compose logs -f

# 清理命令
clean: ## 清理构建产物
	rm -rf bin/
	rm -rf src/*/target/
	rm -rf src/*/coverage.out

docker-clean: ## 清理 Docker 资源
	docker-compose down -v
	docker system prune -f

# 完整流程
ci: lint test build ## CI 流程
	@echo "CI 流程完成"

all: clean dev db-migrate db-seed run ## 完整启动流程
	@echo "系统已启动"
