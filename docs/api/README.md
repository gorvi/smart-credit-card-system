# API 接口文档

## 基础信息

- **Base URL**: `https://api.creditcard.example.com/v1`
- **认证方式**: Bearer Token (JWT)
- **Content-Type**: `application/json`

## 认证

### 获取 Token
```http
POST /auth/token
Content-Type: application/json

{
  "client_id": "your_client_id",
  "client_secret": "your_client_secret"
}
```

### 使用 Token
```http
GET /api/v1/customers/profile
Authorization: Bearer {access_token}
```

---

## 客户相关接口

### 1. 客户注册
```http
POST /api/v1/customers
Authorization: Bearer {token}
Content-Type: application/json

{
  "name": "张三",
  "id_type": "ID_CARD",
  "id_number": "310***********1234",
  "mobile": "13800138000",
  "email": "zhangsan@example.com",
  "address": {
    "province": "上海",
    "city": "上海市",
    "district": "浦东新区",
    "detail": "张江高科技园区"
  },
  "occupation": "SOFTWARE_ENGINEER",
  "annual_income": 300000
}
```

**响应:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "customer_id": "CUST202403010001",
    "status": "PENDING_VERIFICATION",
    "created_at": "2024-03-01T10:00:00Z"
  }
}
```

### 2. 获取客户信息
```http
GET /api/v1/customers/{customer_id}
Authorization: Bearer {token}
```

---

## 信用卡申请接口

### 1. 提交申请
```http
POST /api/v1/applications
Authorization: Bearer {token}
Content-Type: application/json

{
  "customer_id": "CUST202403010001",
  "product_code": "PLATINUM_VISA",
  "apply_channel": "MOBILE_APP",
  "referral_code": "",
  "supplementary_cards": [],
  "mailing_address": {
    "type": "HOME",
    "detail": "..."
  }
}
```

### 2. 查询申请状态
```http
GET /api/v1/applications/{application_id}/status
Authorization: Bearer {token}
```

**响应:**
```json
{
  "code": 200,
  "data": {
    "application_id": "APP202403010001",
    "status": "APPROVED",
    "approval_amount": 50000,
    "decision": "AUTO_APPROVED",
    "decision_time": "2024-03-01T10:05:00Z",
    "card_number": "6222********1234",
    "expire_date": "2029-03"
  }
}
```

---

## 额度相关接口

### 1. 查询额度
```http
GET /api/v1/cards/{card_id}/limit
Authorization: Bearer {token}
```

**响应:**
```json
{
  "code": 200,
  "data": {
    "card_id": "CARD202403010001",
    "total_limit": 50000,
    "available_limit": 45000,
    "cash_limit": 25000,
    "used_limit": 5000,
    "temp_limit": 0,
    "temp_limit_expire": null
  }
}
```

### 2. 申请调额
```http
POST /api/v1/cards/{card_id}/limit-adjustment
Authorization: Bearer {token}
Content-Type: application/json

{
  "adjustment_type": "PERMANENT",
  "requested_amount": 80000,
  "reason": "INCOME_INCREASE",
  "supporting_documents": [
    {
      "type": "INCOME_PROOF",
      "url": "https://..."
    }
  ]
}
```

---

## 交易相关接口

### 1. 交易授权（预授权）
```http
POST /api/v1/transactions/authorize
Authorization: Bearer {token}
Content-Type: application/json

{
  "card_id": "CARD202403010001",
  "merchant_id": "MERCHANT123456",
  "merchant_name": "Apple Store",
  "merchant_category": "ELECTRONICS",
  "amount": 9999.00,
  "currency": "CNY",
  "transaction_type": "PURCHASE",
  "device_info": {
    "device_id": "...",
    "ip_address": "...",
    "gps_location": "..."
  }
}
```

**响应:**
```json
{
  "code": 200,
  "data": {
    "transaction_id": "TXN202403010001",
    "status": "APPROVED",
    "auth_code": "123456",
    "risk_score": 15.5,
    "message": "交易成功"
  }
}
```

### 2. 查询交易明细
```http
GET /api/v1/cards/{card_id}/transactions?start_date=2024-03-01&end_date=2024-03-31
Authorization: Bearer {token}
```

### 3. 查询账单
```http
GET /api/v1/cards/{card_id}/statements/{statement_id}
Authorization: Bearer {token}
```

---

## 还款相关接口

### 1. 查询应还金额
```http
GET /api/v1/cards/{card_id}/repayment
Authorization: Bearer {token}
```

**响应:**
```json
{
  "code": 200,
  "data": {
    "current_balance": 5000.00,
    "minimum_payment": 500.00,
    "statement_balance": 5000.00,
    "payment_due_date": "2024-04-10",
    "available_credit": 45000.00
  }
}
```

### 2. 发起还款
```http
POST /api/v1/cards/{card_id}/repayment
Authorization: Bearer {token}
Content-Type: application/json

{
  "repayment_type": "FULL",
  "amount": 5000.00,
  "payment_method": "DEBIT_CARD",
  "debit_card_id": "DEBIT202403010001"
}
```

---

## 错误码说明

| 错误码 | 说明 | 处理建议 |
|--------|------|----------|
| 200 | 成功 | - |
| 400 | 请求参数错误 | 检查请求参数 |
| 401 | 未授权 | 检查Token是否有效 |
| 403 | 禁止访问 | 检查权限配置 |
| 404 | 资源不存在 | 检查资源ID |
| 429 | 请求过于频繁 | 降低请求频率 |
| 500 | 服务器内部错误 | 联系技术支持 |
| 1001 | 卡片已冻结 | 联系客服解冻 |
| 1002 | 额度不足 | 申请临时额度 |
| 1003 | 交易被拒绝 | 联系客服 |

---

## 限流说明

- 默认限流: 1000次/分钟
- 高敏感接口: 100次/分钟（如转账、还款）
- 限流头部: `X-RateLimit-Remaining`, `X-RateLimit-Reset`
