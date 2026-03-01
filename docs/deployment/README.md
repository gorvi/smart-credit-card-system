# 部署指南

## 环境要求

### 开发环境
- Docker 20.10+
- Docker Compose 2.0+
- Go 1.21+
- Java 17+
- Node.js 18+

### 生产环境
- Kubernetes 1.28+
- Helm 3.0+
- 至少 3 节点集群
- 推荐配置: 8核16G × 3

## 本地开发部署

### 1. 克隆仓库
```bash
git clone https://github.com/gorvi/smart-credit-card-system.git
cd smart-credit-card-system
```

### 2. 启动基础设施
```bash
# 启动数据库、缓存、消息队列
docker-compose -f infra/docker/docker-compose.dev.yml up -d

# 检查状态
docker-compose ps
```

### 3. 初始化数据库
```bash
# 运行数据库迁移
make db-migrate

# 加载种子数据
make db-seed
```

### 4. 启动服务
```bash
# 方式1: 使用 Makefile
make dev

# 方式2: 单独启动
cd src/customer-service && go run main.go
cd src/product-service && ./mvnw spring-boot:run
```

## 生产环境部署

### 1. 准备 Kubernetes 集群
```bash
# 创建命名空间
kubectl create namespace credit-card-system

# 配置存储类（如使用云厂商）
kubectl apply -f infra/k8s/storage-class.yaml
```

### 2. 部署数据库
```bash
# 部署 TiDB（推荐生产使用）
helm repo add pingcap https://charts.pingcap.org
helm install tidb-cluster pingcap/tidb-cluster -n credit-card-system

# 或部署 MySQL
kubectl apply -f infra/k8s/mysql.yaml
```

### 3. 部署中间件
```bash
# Redis
kubectl apply -f infra/k8s/redis.yaml

# Kafka
kubectl apply -f infra/k8s/kafka.yaml

# Elasticsearch
kubectl apply -f infra/k8s/elasticsearch.yaml
```

### 4. 部署业务服务
```bash
# 使用 Helm 部署
helm upgrade --install credit-card-system ./helm-chart \
  --namespace credit-card-system \
  --values values-production.yaml

# 或使用 kubectl
kubectl apply -f infra/k8s/services/ -n credit-card-system
```

### 5. 配置 Ingress
```bash
# 部署 Nginx Ingress
kubectl apply -f infra/k8s/ingress.yaml

# 配置域名和证书
kubectl apply -f infra/k8s/certificate.yaml
```

## Docker Compose 部署（单机）

适合测试或小规模部署：

```bash
# 启动所有服务
docker-compose up -d

# 查看日志
docker-compose logs -f

# 停止服务
docker-compose down

# 完全清理（包括数据）
docker-compose down -v
```

## 云厂商部署

### 阿里云 ACK
```bash
# 使用 Terraform 一键部署
cd infra/terraform/alicloud
terraform init
terraform apply
```

### AWS EKS
```bash
cd infra/terraform/aws
terraform init
terraform apply
```

## 监控与日志

### 部署监控栈
```bash
# Prometheus + Grafana
kubectl apply -f infra/k8s/monitoring/

# 访问 Grafana
kubectl port-forward svc/grafana 3000:3000 -n monitoring
```

### 日志收集
```bash
# Fluentd/ELK
kubectl apply -f infra/k8s/logging/
```

## 备份与恢复

### 数据库备份
```bash
# 自动备份配置
kubectl apply -f infra/k8s/backup/cronjob.yaml

# 手动备份
make backup

# 恢复
make restore BACKUP_FILE=backup_20240301.sql
```

## 故障排查

### 查看服务状态
```bash
kubectl get pods -n credit-card-system
kubectl get svc -n credit-card-system
```

### 查看日志
```bash
kubectl logs -f deployment/customer-service -n credit-card-system
```

### 进入容器
```bash
kubectl exec -it pod/customer-service-xxx -n credit-card-system -- /bin/sh
```

## 性能优化

### JVM 参数
```bash
-Xms2g -Xmx2g
-XX:+UseG1GC
-XX:MaxGCPauseMillis=100
```

### Go 参数
```bash
GOMAXPROCS=4
GOMEMLIMIT=4GiB
```

### 数据库连接池
```yaml
spring:
  datasource:
    hikari:
      maximum-pool-size: 20
      minimum-idle: 5
      connection-timeout: 30000
```
