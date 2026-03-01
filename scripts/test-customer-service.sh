#!/bin/bash
# 客户中心服务测试脚本
# 用法: ./scripts/test-customer-service.sh

set -e

BASE_URL="http://localhost:8081"
CUSTOMER_ID=""

echo "========================================"
echo "🧪 客户中心服务测试"
echo "========================================"

# 检查服务是否运行
echo ""
echo "1️⃣  检查服务健康状态..."
if ! curl -s ${BASE_URL}/health | grep -q '"status":"UP"'; then
    echo "❌ 服务未启动，请先运行: make dev"
    exit 1
fi
echo "✅ 服务运行正常"

# 测试创建客户
echo ""
echo "2️⃣  测试创建客户..."
CREATE_RESPONSE=$(curl -s -X POST ${BASE_URL}/api/v1/customers \
  -H "Content-Type: application/json" \
  -d '{
    "name": "测试用户-'$(date +%s)'",
    "id_type": "ID_CARD",
    "id_number": "'$(date +%s)'1234",
    "mobile": "139'$(date +%S%N | cut -c1-8)'",
    "email": "test@example.com",
    "occupation": "ENGINEER",
    "annual_income": 500000
  }')

echo "响应: $CREATE_RESPONSE"

# 提取客户ID
CUSTOMER_ID=$(echo $CREATE_RESPONSE | grep -o '"customer_id":"[^"]*"' | cut -d'"' -f4)

if [ -z "$CUSTOMER_ID" ]; then
    echo "❌ 创建客户失败"
    exit 1
fi

echo "✅ 客户创建成功，ID: $CUSTOMER_ID"

# 测试查询客户
echo ""
echo "3️⃣  测试查询客户..."
GET_RESPONSE=$(curl -s ${BASE_URL}/api/v1/customers/${CUSTOMER_ID})
echo "响应: $GET_RESPONSE"

if echo "$GET_RESPONSE" | grep -q "\"code\":200"; then
    echo "✅ 查询客户成功"
else
    echo "❌ 查询客户失败"
    exit 1
fi

# 测试更新客户
echo ""
echo "4️⃣  测试更新客户..."
UPDATE_RESPONSE=$(curl -s -X PUT ${BASE_URL}/api/v1/customers/${CUSTOMER_ID} \
  -H "Content-Type: application/json" \
  -d '{
    "email": "updated@example.com",
    "annual_income": 600000
  }')
echo "响应: $UPDATE_RESPONSE"

if echo "$UPDATE_RESPONSE" | grep -q "\"code\":200"; then
    echo "✅ 更新客户成功"
else
    echo "❌ 更新客户失败"
    exit 1
fi

# 测试查询列表
echo ""
echo "5️⃣  测试查询客户列表..."
LIST_RESPONSE=$(curl -s "${BASE_URL}/api/v1/customers?page=1&size=10")
echo "响应: $LIST_RESPONSE"

if echo "$LIST_RESPONSE" | grep -q "\"code\":200"; then
    TOTAL=$(echo $LIST_RESPONSE | grep -o '"total":[0-9]*' | cut -d':' -f2)
    echo "✅ 查询列表成功，共 $TOTAL 条记录"
else
    echo "❌ 查询列表失败"
    exit 1
fi

# 测试删除客户
echo ""
echo "6️⃣  测试删除客户（软删除）..."
DELETE_RESPONSE=$(curl -s -X DELETE ${BASE_URL}/api/v1/customers/${CUSTOMER_ID})
echo "响应: $DELETE_RESPONSE"

if echo "$DELETE_RESPONSE" | grep -q "\"code\":200"; then
    echo "✅ 删除客户成功"
else
    echo "❌ 删除客户失败"
    exit 1
fi

# 验证删除
echo ""
echo "7️⃣  验证客户已删除..."
GET_DELETED=$(curl -s ${BASE_URL}/api/v1/customers/${CUSTOMER_ID})
echo "响应: $GET_DELETED"

if echo "$GET_DELETED" | grep -q "ACTIVE"; then
    echo "❌ 客户状态仍为 ACTIVE，删除未生效"
else
    echo "✅ 客户状态已变更"
fi

echo ""
echo "========================================"
echo "🎉 所有测试通过!"
echo "========================================"
