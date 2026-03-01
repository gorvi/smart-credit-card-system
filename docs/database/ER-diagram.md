# 智能信用卡系统 - 数据库设计

> 版本: v0.1.0  
> 数据库: MySQL 8.0  
> 字符集: utf8mb4

---

## 📊 ER 关系图

```
┌─────────────────┐       ┌─────────────────┐       ┌─────────────────┐
│    customers    │       │     cards       │       │  card_accounts  │
├─────────────────┤       ├─────────────────┤       ├─────────────────┤
│ PK customer_id  │◄──────┤ PK card_id      │◄──────┤ PK account_id   │
│    name         │       │ FK customer_id  │       │ FK card_id      │
│    id_number    │       │    card_number  │       │    currency     │
│    mobile       │       │    card_type    │       │    total_limit  │
│    email        │       │    status       │       │    used_limit   │
│    status       │       │    expire_date  │       │    available    │
│    created_at   │       │    created_at   │       │    status       │
└─────────────────┘       └─────────────────┘       └─────────────────┘
         │
         │ 1:N
         ▼
┌─────────────────┐       ┌─────────────────┐       ┌─────────────────┐
│customer_addresses│      │  transactions   │       │   statements    │
├─────────────────┤       ├─────────────────┤       ├─────────────────┤
│ PK address_id   │       │ PK transaction_id│      │ PK statement_id │
│ FK customer_id  │       │ FK card_id      │◄──────┤ FK card_id      │
│    type         │       │    type         │       │    bill_date    │
│    province     │       │    amount       │       │    due_date     │
│    city         │       │    currency     │       │    total_amount │
│    detail       │       │    merchant     │       │    min_payment  │
│    is_default   │       │    status       │       │    status       │
└─────────────────┘       │    created_at   │       └─────────────────┘
                          └─────────────────┘                │
                                                             │
                          ┌─────────────────┐                │
                          │  repayments     │◄───────────────┘
                          ├─────────────────┤
                          │ PK repayment_id │
                          │ FK statement_id │
                          │    amount       │
                          │    method       │
                          │    status       │
                          │    created_at   │
                          └─────────────────┘

┌─────────────────┐       ┌─────────────────┐
│  risk_rules     │       │  risk_blacklist │
├─────────────────┤       ├─────────────────┤
│ PK rule_id      │       │ PK blacklist_id │
│    rule_name    │       │    type         │
│    rule_type    │       │    value        │
│    conditions   │       │    reason       │
│    action       │       │    expire_at    │
│    priority     │       │    created_at   │
│    status       │       └─────────────────┘
└─────────────────┘
```

---

## 📋 表结构设计

### 1. customers - 客户信息表

存储客户基本信息，是系统的核心主数据。

```sql
CREATE TABLE customers (
    customer_id         VARCHAR(32) PRIMARY KEY COMMENT '客户ID，如 CUST202403010001',
    name                VARCHAR(100) NOT NULL COMMENT '客户姓名',
    id_type             VARCHAR(20) NOT NULL DEFAULT 'ID_CARD' COMMENT '证件类型：ID_CARD身份证',
    id_number           VARCHAR(18) NOT NULL COMMENT '证件号码，加密存储',
    mobile              VARCHAR(20) NOT NULL COMMENT '手机号',
    email               VARCHAR(100) COMMENT '邮箱',
    occupation          VARCHAR(50) COMMENT '职业',
    annual_income       DECIMAL(15,2) COMMENT '年收入',
    risk_level          VARCHAR(20) DEFAULT 'NORMAL' COMMENT '风险等级：LOW/NORMAL/HIGH',
    status              VARCHAR(20) DEFAULT 'ACTIVE' COMMENT '状态：ACTIVE/INACTIVE/BLOCKED',
    created_at          DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at          DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    
    INDEX idx_mobile (mobile),
    INDEX idx_id_number (id_number),
    INDEX idx_status (status),
    INDEX idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='客户信息表';
```

**字段说明:**
| 字段 | 类型 | 说明 |
|------|------|------|
| customer_id | VARCHAR(32) | 业务主键，非自增，格式：CUST+年月日+序号 |
| id_number | VARCHAR(18) | 身份证号，生产环境需加密 |
| risk_level | VARCHAR(20) | 客户风险评级，用于风控决策 |
| status | VARCHAR(20) | 客户状态，BLOCKED为风控黑名单 |

---

### 2. customer_addresses - 客户地址表

存储客户的多地址信息（家庭/工作/邮寄）。

```sql
CREATE TABLE customer_addresses (
    address_id          BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY COMMENT '地址ID',
    customer_id         VARCHAR(32) NOT NULL COMMENT '客户ID',
    address_type        VARCHAR(20) NOT NULL COMMENT '地址类型：HOME家庭/WORK工作/MAILING邮寄',
    province            VARCHAR(50) NOT NULL COMMENT '省份',
    city                VARCHAR(50) NOT NULL COMMENT '城市',
    district            VARCHAR(50) COMMENT '区县',
    detail              VARCHAR(200) NOT NULL COMMENT '详细地址',
    postal_code         VARCHAR(10) COMMENT '邮编',
    is_default          TINYINT(1) DEFAULT 0 COMMENT '是否默认地址',
    created_at          DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at          DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    INDEX idx_customer_id (customer_id),
    INDEX idx_address_type (address_type),
    FOREIGN KEY (customer_id) REFERENCES customers(customer_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='客户地址表';
```

---

### 3. cards - 卡片信息表

存储信用卡实体信息。

```sql
CREATE TABLE cards (
    card_id             VARCHAR(32) PRIMARY KEY COMMENT '卡片ID，如 CARD202403010001',
    customer_id         VARCHAR(32) NOT NULL COMMENT '客户ID',
    product_code        VARCHAR(20) NOT NULL COMMENT '产品代码',
    card_number         VARCHAR(19) NOT NULL COMMENT '卡号，加密存储，显示后4位',
    cvv                 VARCHAR(4) COMMENT 'CVV，加密存储',
    card_type           VARCHAR(20) NOT NULL DEFAULT 'CREDIT' COMMENT '卡片类型：CREDIT信用卡/DEBIT借记卡',
    card_level          VARCHAR(20) DEFAULT 'STANDARD' COMMENT '卡片等级：STANDARD/GOLD/PLATINUM',
    status              VARCHAR(20) DEFAULT 'PENDING' COMMENT '状态：PENDING待激活/ACTIVE正常/FROZEN冻结/CLOSED销卡',
    expire_date         DATE NOT NULL COMMENT '有效期',
    open_date           DATE COMMENT '开卡日期',
    close_date          DATE COMMENT '销卡日期',
    pin_retry_count     TINYINT DEFAULT 0 COMMENT '密码重试次数',
    is_pin_locked       TINYINT(1) DEFAULT 0 COMMENT '是否密码锁定',
    created_at          DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at          DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    INDEX idx_customer_id (customer_id),
    INDEX idx_card_number (card_number),
    INDEX idx_status (status),
    INDEX idx_expire_date (expire_date),
    FOREIGN KEY (customer_id) REFERENCES customers(customer_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='卡片信息表';
```

**状态流转:**
```
PENDING(申请中) → ACTIVE(已激活) → FROZEN(冻结) → CLOSED(销卡)
                       ↓
                   LOCKED(锁定)
```

---

### 4. card_accounts - 卡片账户表

存储卡片的额度账户信息，一张卡可能有多个币种账户。

```sql
CREATE TABLE card_accounts (
    account_id          VARCHAR(32) PRIMARY KEY COMMENT '账户ID',
    card_id             VARCHAR(32) NOT NULL COMMENT '卡片ID',
    currency            VARCHAR(3) NOT NULL DEFAULT 'CNY' COMMENT '币种：CNY/USD/EUR等',
    total_limit         DECIMAL(15,2) NOT NULL DEFAULT 0 COMMENT '总额度',
    cash_limit          DECIMAL(15,2) NOT NULL DEFAULT 0 COMMENT '取现额度',
    used_limit          DECIMAL(15,2) NOT NULL DEFAULT 0 COMMENT '已用额度',
    available_limit     DECIMAL(15,2) NOT NULL DEFAULT 0 COMMENT '可用额度',
    temp_limit          DECIMAL(15,2) DEFAULT 0 COMMENT '临时额度',
    temp_limit_expire   DATE COMMENT '临时额度到期日',
    min_payment         DECIMAL(15,2) DEFAULT 0 COMMENT '最低还款额',
    status              VARCHAR(20) DEFAULT 'ACTIVE' COMMENT '状态',
    created_at          DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at          DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    INDEX idx_card_id (card_id),
    INDEX idx_currency (currency),
    UNIQUE KEY uk_card_currency (card_id, currency),
    FOREIGN KEY (card_id) REFERENCES cards(card_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='卡片账户表';
```

**额度计算公式:**
```
available_limit = total_limit + temp_limit - used_limit
```

---

### 5. transactions - 交易记录表

存储所有交易授权记录，是核心交易表。

```sql
CREATE TABLE transactions (
    transaction_id      VARCHAR(32) PRIMARY KEY COMMENT '交易ID，如 TXN202403010001',
    card_id             VARCHAR(32) NOT NULL COMMENT '卡片ID',
    account_id          VARCHAR(32) NOT NULL COMMENT '账户ID',
    transaction_type    VARCHAR(20) NOT NULL COMMENT '交易类型：PURCHASE消费/CASH_ADVANCE取现/REPAYMENT还款/REFUND退款',
    entry_type          VARCHAR(10) NOT NULL COMMENT '借贷方向：DEBIT借/CREDIT贷',
    amount              DECIMAL(15,2) NOT NULL COMMENT '交易金额',
    currency            VARCHAR(3) NOT NULL DEFAULT 'CNY' COMMENT '币种',
    merchant_id         VARCHAR(50) COMMENT '商户ID',
    merchant_name       VARCHAR(200) COMMENT '商户名称',
    merchant_category   VARCHAR(20) COMMENT '商户MCC类别码',
    merchant_country    VARCHAR(3) COMMENT '商户国家',
    auth_code           VARCHAR(6) COMMENT '授权码',
    reference_number    VARCHAR(20) COMMENT '交易参考号',
    terminal_id         VARCHAR(20) COMMENT '终端号',
    device_id           VARCHAR(50) COMMENT '设备ID',
    ip_address          VARCHAR(50) COMMENT 'IP地址',
    gps_location        VARCHAR(100) COMMENT 'GPS位置',
    risk_score          DECIMAL(5,2) COMMENT '风控评分',
    risk_decision       VARCHAR(20) COMMENT '风控决策：APPROVE通过/DECLINE拒绝/CHALLENGE挑战',
    status              VARCHAR(20) DEFAULT 'PENDING' COMMENT '状态：PENDING处理中/COMPLETED成功/FAILED失败/REVERSED冲正',
    posted_at           DATETIME COMMENT '入账时间',
    settled_at          DATETIME COMMENT '清算时间',
    created_at          DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at          DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    INDEX idx_card_id (card_id),
    INDEX idx_account_id (account_id),
    INDEX idx_transaction_type (transaction_type),
    INDEX idx_status (status),
    INDEX idx_created_at (created_at),
    INDEX idx_merchant_id (merchant_id),
    INDEX idx_reference_number (reference_number),
    FOREIGN KEY (card_id) REFERENCES cards(card_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='交易记录表';
```

**交易类型:**
| 类型 | 说明 | 借贷方向 |
|------|------|----------|
| PURCHASE | 消费 | DEBIT |
| CASH_ADVANCE | 取现 | DEBIT |
| REPAYMENT | 还款 | CREDIT |
| REFUND | 退款 | CREDIT |
| ADJUSTMENT | 调整 | DEBIT/CREDIT |
| FEE | 费用 | DEBIT |
| INTEREST | 利息 | DEBIT |

---

### 6. statements - 账单表

存储每月账单信息。

```sql
CREATE TABLE statements (
    statement_id        VARCHAR(32) PRIMARY KEY COMMENT '账单ID',
    card_id             VARCHAR(32) NOT NULL COMMENT '卡片ID',
    account_id          VARCHAR(32) NOT NULL COMMENT '账户ID',
    statement_month     VARCHAR(6) NOT NULL COMMENT '账单月份，如 202403',
    bill_date           DATE NOT NULL COMMENT '账单日',
    due_date            DATE NOT NULL COMMENT '到期还款日',
    opening_balance     DECIMAL(15,2) DEFAULT 0 COMMENT '上期账单金额',
    new_charges         DECIMAL(15,2) DEFAULT 0 COMMENT '本期新消费',
    payments            DECIMAL(15,2) DEFAULT 0 COMMENT '本期还款',
    credits             DECIMAL(15,2) DEFAULT 0 COMMENT '本期退款/调整',
    fees                DECIMAL(15,2) DEFAULT 0 COMMENT '本期费用',
    interest            DECIMAL(15,2) DEFAULT 0 COMMENT '本期利息',
    closing_balance     DECIMAL(15,2) NOT NULL COMMENT '本期账单金额',
    min_payment         DECIMAL(15,2) NOT NULL COMMENT '最低还款额',
    status              VARCHAR(20) DEFAULT 'UNPAID' COMMENT '状态：UNPAID未还清/PARTIAL部分还/PAID已还清',
    created_at          DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at          DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    INDEX idx_card_id (card_id),
    INDEX idx_statement_month (statement_month),
    INDEX idx_due_date (due_date),
    INDEX idx_status (status),
    UNIQUE KEY uk_card_month (card_id, statement_month),
    FOREIGN KEY (card_id) REFERENCES cards(card_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='账单表';
```

---

### 7. repayments - 还款记录表

存储还款明细。

```sql
CREATE TABLE repayments (
    repayment_id        VARCHAR(32) PRIMARY KEY COMMENT '还款ID',
    statement_id        VARCHAR(32) COMMENT '关联账单ID',
    card_id             VARCHAR(32) NOT NULL COMMENT '卡片ID',
    repayment_type      VARCHAR(20) NOT NULL COMMENT '还款类型：FULL全额/MINIMUM最低/PARTIAL部分',
    amount              DECIMAL(15,2) NOT NULL COMMENT '还款金额',
    currency            VARCHAR(3) DEFAULT 'CNY' COMMENT '币种',
    payment_method      VARCHAR(20) NOT NULL COMMENT '还款方式：DEBIT_CARD借记卡/ALIPAY支付宝/WECHAT微信/BANK_TRANSFER转账',
    payment_source      VARCHAR(100) COMMENT '还款来源账号',
    status              VARCHAR(20) DEFAULT 'PROCESSING' COMMENT '状态：PROCESSING处理中/SUCCESS成功/FAILED失败',
    error_message       VARCHAR(500) COMMENT '失败原因',
    completed_at        DATETIME COMMENT '完成时间',
    created_at          DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at          DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    INDEX idx_statement_id (statement_id),
    INDEX idx_card_id (card_id),
    INDEX idx_status (status),
    INDEX idx_created_at (created_at),
    FOREIGN KEY (statement_id) REFERENCES statements(statement_id),
    FOREIGN KEY (card_id) REFERENCES cards(card_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='还款记录表';
```

---

### 8. risk_rules - 风控规则表

存储风控规则配置。

```sql
CREATE TABLE risk_rules (
    rule_id             BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    rule_name           VARCHAR(100) NOT NULL COMMENT '规则名称',
    rule_code           VARCHAR(50) NOT NULL UNIQUE COMMENT '规则代码',
    rule_type           VARCHAR(20) NOT NULL COMMENT '规则类型：LIMIT限额/VELOCITY频度/GEO地理/BLACKLIST黑名单',
    description         VARCHAR(500) COMMENT '规则描述',
    conditions          JSON NOT NULL COMMENT '规则条件JSON',
    action              VARCHAR(20) NOT NULL DEFAULT 'DECLINE' COMMENT '动作：APPROVE通过/DECLINE拒绝/CHALLENGE挑战/REVIEW人工审核',
    priority            INT DEFAULT 100 COMMENT '优先级，数字越小优先级越高',
    status              VARCHAR(20) DEFAULT 'ACTIVE' COMMENT '状态：ACTIVE启用/DISABLED禁用',
    effective_date      DATE COMMENT '生效日期',
    expire_date         DATE COMMENT '失效日期',
    created_by          VARCHAR(50) COMMENT '创建人',
    created_at          DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at          DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    INDEX idx_rule_type (rule_type),
    INDEX idx_status (status),
    INDEX idx_priority (priority)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='风控规则表';
```

**规则条件示例:**
```json
{
  "limit_type": "DAILY_AMOUNT",
  "max_amount": 50000,
  "currency": "CNY"
}
```

---

### 9. risk_blacklist - 风控名单表

存储黑名单、灰名单、白名单。

```sql
CREATE TABLE risk_blacklist (
    blacklist_id        BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    blacklist_type      VARCHAR(20) NOT NULL COMMENT '名单类型：BLACK黑名单/GRAY灰名单/WHITE白名单',
    entity_type         VARCHAR(20) NOT NULL COMMENT '实体类型：CARD卡号/CUSTOMER客户/MERCHANT商户/DEVICE设备/IP地址',
    entity_value        VARCHAR(100) NOT NULL COMMENT '实体值',
    reason              VARCHAR(500) COMMENT '列入原因',
    source              VARCHAR(50) COMMENT '来源：SYSTEM系统/MANUAL人工/THIRDPARTY第三方',
    risk_level          VARCHAR(20) DEFAULT 'HIGH' COMMENT '风险等级',
    effective_date      DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '生效时间',
    expire_date         DATETIME COMMENT '失效时间',
    created_by          VARCHAR(50) COMMENT '创建人',
    created_at          DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at          DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    INDEX idx_blacklist_type (blacklist_type),
    INDEX idx_entity_type_value (entity_type, entity_value),
    INDEX idx_expire_date (expire_date),
    INDEX idx_risk_level (risk_level)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='风控名单表';
```

---

## 🔗 表关系总结

| 主表 | 从表 | 关系 | 外键 |
|------|------|------|------|
| customers | customer_addresses | 1:N | customer_id |
| customers | cards | 1:N | customer_id |
| cards | card_accounts | 1:N | card_id |
| cards | transactions | 1:N | card_id |
| cards | statements | 1:N | card_id |
| cards | repayments | 1:N | card_id |
| statements | repayments | 1:N | statement_id |

---

## 📈 索引策略

### 高频查询索引
1. **客户查询**: `mobile`, `id_number`
2. **卡片查询**: `card_number`, `customer_id`
3. **交易查询**: `card_id`, `created_at`, `reference_number`
4. **账单查询**: `card_id`, `statement_month`

### 风控查询索引
1. **黑名单查询**: `entity_type`, `entity_value`
2. **交易风控**: `merchant_id`, `device_id`, `ip_address`

---

## 🔄 数据流转

### 开卡流程
```
customers (创建客户)
    ↓
cards (申请卡片)
    ↓
card_accounts (创建账户，初始化额度)
```

### 交易流程
```
transactions (交易授权)
    ↓
card_accounts (更新可用额度)
    ↓
statements (入账后更新账单)
```

### 还款流程
```
repayments (发起还款)
    ↓
card_accounts (恢复可用额度)
    ↓
statements (更新账单状态)
```

---

## 📝 设计原则

1. **业务主键**: 使用有意义的业务ID（如CUST202403010001），便于排查问题
2. **软删除**: 核心表使用status字段标记状态，不物理删除
3. **金额精度**: 使用DECIMAL(15,2)，支持最大999,999,999,999.99
4. **时区统一**: 所有时间字段使用UTC存储，应用层转换
5. **敏感加密**: 卡号、身份证号、CVV等敏感字段需加密存储

---

## ✅ 检查清单

- [x] 表结构设计完成
- [x] 索引策略确定
- [x] 外键关系建立
- [ ] 迁移脚本编写 (下一步)
- [ ] 种子数据准备
- [ ] 性能压测验证
