# 客户中心服务测试指南

## 🚀 快速启动测试环境

### 1. 启动数据库
```bash
# 使用 Docker 启动 MySQL 和 Redis
docker-compose up -d mysql redis

# 等待 10 秒让数据库就绪
sleep 10
```

### 2. 初始化数据库
```bash
# 执行迁移脚本
mysql -h localhost -u root -proot123 credit_card < db/migrations/001_init_schema.sql

# 加载种子数据
mysql -h localhost -u root -proot123 credit_card < db/seeds/001_test_data.sql
```

### 3. 启动服务
```bash
# 方式 1: 使用 Make
make dev

# 方式 2: 直接启动
cd src/customer-service
go mod tidy
go run main.go

# 服务启动在 http://localhost:8081
```

---

## 🧪 API 测试

### 健康检查
```bash
# 检查服务是否运行
curl http://localhost:8081/health

# 预期响应
{
  "code": 200,
  "message": "success",
  "data": {
    "service": "customer-service",
    "version": "0.1.0",
    "status": "UP"
  }
}
```

### 创建客户
```bash
curl -X POST http://localhost:8081/api/v1/customers \
  -H "Content-Type: application/json" \
  -d '{
    "name": "测试用户",
    "id_type": "ID_CARD",
    "id_number": "110101199001011234",
    "mobile": "13900139000",
    "email": "test@example.com",
    "occupation": "ENGINEER",
    "annual_income": 500000
  }'

# 预期响应 (201 Created)
{
  "code": 201,
  "message": "Customer created successfully",
  "data": {
    "customer_id": "CUST202603010001",
    "name": "测试用户",
    "id_type": "ID_CARD",
    "id_number": "110101199001011234",
    "mobile": "13900139000",
    "email": "test@example.com",
    "occupation": "ENGINEER",
    "annual_income": 500000,
    "risk_level": "NORMAL",
    "status": "ACTIVE",
    "created_at": "2026-03-01T10:00:00Z",
    "updated_at": "2026-03-01T10:00:00Z"
  }
}
```

### 查询客户
```bash
# 使用刚才创建的客户ID
curl http://localhost:8081/api/v1/customers/CUST202603010001

# 或者查询种子数据中的客户
curl http://localhost:8081/api/v1/customers/CUST202403010001
```

### 更新客户
```bash
curl -X PUT http://localhost:8081/api/v1/customers/CUST202603010001 \
  -H "Content-Type: application/json" \
  -d '{
    "email": "newemail@example.com",
    "annual_income": 600000
  }'
```

### 删除客户（软删除）
```bash
curl -X DELETE http://localhost:8081/api/v1/customers/CUST202603010001
```

### 查询客户列表
```bash
# 基础查询
curl http://localhost:8081/api/v1/customers

# 带分页
curl "http://localhost:8081/api/v1/customers?page=1&size=5"

# 按状态筛选
curl "http://localhost:8081/api/v1/customers?status=ACTIVE"

# 按手机号模糊查询
curl "http://localhost:8081/api/v1/customers?mobile=138"

# 按姓名模糊查询
curl "http://localhost:8081/api/v1/customers?name=张"
```

---

## 📋 测试脚本

创建测试脚本文件：

```bash
# 创建测试脚本目录
mkdir -p scripts/tests
```
