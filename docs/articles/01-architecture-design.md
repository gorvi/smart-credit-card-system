# 从0到1设计智能信用卡核心系统：架构与数据库实践

> 作者：郜洪伟  
> 背景：10年银行信用卡系统经验，正在转型AI独立开发者  
> 项目：[智能信用卡系统](https://github.com/gorvi/smart-credit-card-system)  
> 时间：2026年3月

---

## 前言

作为一名在传统银行干了10年信用卡系统的"老开发"，我见证了从IBM大型机到分布式架构的变迁。2024年，我决定用AI工具（Cursor/Claude）重新设计一个现代化的智能信用卡系统。

这不是一个玩具项目，而是一个**可用于生产环境参考**的架构设计。

---

## 一、为什么重新设计？

### 传统架构的问题

我在平安银行参与的信用卡核心系统，虽然稳定，但有以下痛点：

1. **单体巨石**：所有业务耦合在一个系统中，改一个小功能需要全量发布
2. **响应速度慢**：核心交易100ms+，无法满足实时风控需求
3. **AI能力薄弱**：风控依赖规则引擎，缺乏智能决策
4. **扩展困难**：大促时扩容需要数小时准备

### 新架构的目标

- **云原生**：容器化、微服务、DevOps
- **AI驱动**：智能审批、实时风控、动态调额
- **金融级**：ACID事务、数据一致性、高可用
- **可演进**：MVP 3个月可上线，逐步完善

---

## 二、系统架构设计

### 整体架构图

```
┌─────────────────────────────────────────────────────────────┐
│                     渠道接入层 (Gateway)                      │
│  App │ 小程序 │ H5 │ 开放API │ 第三方合作                      │
└─────────────────────────────────────────────────────────────┘
                              │
┌─────────────────────────────────────────────────────────────┐
│                     业务中台层 (Business Services)            │
│  客户中心 │ 产品中心 │ 额度中心 │ 交易中心 │ 风控中心         │
└─────────────────────────────────────────────────────────────┘
                              │
┌─────────────────────────────────────────────────────────────┐
│                     AI 智能层 (AI Engine)                    │
│  智能审批 │ 实时风控 │ 智能客服 │ 智能营销 │ 反欺诈          │
└─────────────────────────────────────────────────────────────┘
```

### 分层设计原则

| 层级 | 职责 | 技术选型 |
|------|------|----------|
| 接入层 | 统一入口、协议转换、限流 | Spring Cloud Gateway |
| 业务层 | 领域服务、业务逻辑 | Go/Java 微服务 |
| AI层 | 模型推理、智能决策 | Python + TensorFlow |
| 数据层 | 存储、缓存、消息 | MySQL/Redis/Kafka |

### 服务划分策略

**按领域划分**，而非按技术划分：

- **customer-service**：客户生命周期管理
- **card-service**：卡片生命周期+额度管理
- **transaction-service**：交易授权+清算
- **risk-service**：风控规则+模型

每个服务独立数据库，通过API通信。

---

## 三、数据库设计实践

### 核心原则

1. **业务主键**：使用有意义的ID（如`CUST202403010001`），便于排查
2. **软删除**：用`status`字段，不物理删除
3. **金额精度**：`DECIMAL(15,2)`，支持万亿级
4. **时区统一**：UTC存储，应用层转换

### 表结构设计

#### 1. 客户表 (customers)

```sql
CREATE TABLE customers (
    customer_id    VARCHAR(32) PRIMARY KEY,  -- 业务ID
    name           VARCHAR(100) NOT NULL,
    id_number      VARCHAR(18) NOT NULL,      -- 加密存储
    mobile         VARCHAR(20) NOT NULL,
    risk_level     VARCHAR(20) DEFAULT 'NORMAL',
    status         VARCHAR(20) DEFAULT 'ACTIVE',
    created_at     DATETIME DEFAULT CURRENT_TIMESTAMP,
    
    INDEX idx_mobile (mobile),
    INDEX idx_id_number (id_number)
);
```

**设计要点**：
- `customer_id` 格式：`CUST` + 年月日 + 4位序号
- `id_number` 生产环境需加密（AES-256）
- 手机号和身份证都有索引，支持快速查询

#### 2. 卡片表 (cards)

```sql
CREATE TABLE cards (
    card_id        VARCHAR(32) PRIMARY KEY,
    customer_id    VARCHAR(32) NOT NULL,
    card_number    VARCHAR(19) NOT NULL,      -- 加密存储
    cvv            VARCHAR(4),                -- 加密存储
    status         VARCHAR(20) DEFAULT 'PENDING',
    expire_date    DATE NOT NULL,
    
    FOREIGN KEY (customer_id) REFERENCES customers(customer_id)
);
```

**状态流转**：
```
PENDING(申请) → ACTIVE(激活) → FROZEN(冻结)
                     ↓
                  CLOSED(销卡)
```

#### 3. 额度账户表 (card_accounts)

```sql
CREATE TABLE card_accounts (
    account_id       VARCHAR(32) PRIMARY KEY,
    card_id          VARCHAR(32) NOT NULL,
    total_limit      DECIMAL(15,2) NOT NULL DEFAULT 0,
    cash_limit       DECIMAL(15,2) NOT NULL DEFAULT 0,
    used_limit       DECIMAL(15,2) NOT NULL DEFAULT 0,
    available_limit  DECIMAL(15,2) NOT NULL DEFAULT 0,
    temp_limit       DECIMAL(15,2) DEFAULT 0,
    
    FOREIGN KEY (card_id) REFERENCES cards(card_id)
);
```

**额度计算公式**：
```
available_limit = total_limit + temp_limit - used_limit
cash_limit = total_limit × 0.5  -- 取现额度50%
```

#### 4. 交易表 (transactions)

```sql
CREATE TABLE transactions (
    transaction_id   VARCHAR(32) PRIMARY KEY,
    card_id          VARCHAR(32) NOT NULL,
    transaction_type VARCHAR(20) NOT NULL,  -- PURCHASE/CASH_ADVANCE/REPAYMENT
    amount           DECIMAL(15,2) NOT NULL,
    currency         VARCHAR(3) DEFAULT 'CNY',
    merchant_id      VARCHAR(50),
    risk_score       DECIMAL(5,2),           -- 风控评分
    risk_decision    VARCHAR(20),           -- APPROVE/DECLINE/CHALLENGE
    status           VARCHAR(20) DEFAULT 'PENDING',
    
    INDEX idx_card_id (card_id),
    INDEX idx_created_at (created_at),
    INDEX idx_merchant_id (merchant_id)
);
```

**为什么记录风控结果？**
- 便于后续模型训练和效果评估
- 支持争议时的决策回溯

---

## 四、关键设计决策

### 1. 为什么用业务ID而非自增ID？

**自增ID的问题**：
- 分库分表时冲突
- 暴露业务量（竞争对手可以通过ID推算发卡量）
- 排查问题时需要多表join

**业务ID的优势**：
- 包含时间信息，便于归档
- 分片友好（按日期分片）
- 问题排查时一眼识别

### 2. 为什么卡片和账户分离？

一张卡可能支持多币种（人民币+美元），所以：
- `cards` 表存储卡片实体信息
- `card_accounts` 表存储各币种额度

### 3. 软删除还是物理删除？

**金融系统必须软删除**：
- 监管审计要求保留历史数据
- 账务追溯需要
- 防止误操作

实现方式：
```sql
-- 查询时过滤
SELECT * FROM customers WHERE status = 'ACTIVE';

-- 删除时更新状态
UPDATE customers SET status = 'INACTIVE' WHERE customer_id = ?;
```

---

## 五、性能优化策略

### 索引设计

**高频查询场景**：
1. 客户手机号查询 → `INDEX idx_mobile (mobile)`
2. 卡号查询 → `INDEX idx_card_number (card_number)`
3. 交易流水查询 → `INDEX idx_card_id_created_at (card_id, created_at)`

### 分表策略

**交易表按月份分表**：
```sql
-- 2024年3月交易
CREATE TABLE transactions_202403 LIKE transactions;

-- 查询时路由
SELECT * FROM transactions_202403 WHERE card_id = ?;
```

### 读写分离

- 写操作：主库
- 读操作：从库（查询客户信息、交易历史）

---

## 六、AI融合设计

### 智能风控表 (risk_rules)

```sql
CREATE TABLE risk_rules (
    rule_id      BIGINT AUTO_INCREMENT PRIMARY KEY,
    rule_name    VARCHAR(100) NOT NULL,
    rule_type    VARCHAR(20) NOT NULL,  -- LIMIT/VELOCITY/GEO/ML
    conditions   JSON NOT NULL,         -- 规则条件
    action       VARCHAR(20) NOT NULL,  -- APPROVE/DECLINE/CHALLENGE
    priority     INT DEFAULT 100,       -- 优先级
    status       VARCHAR(20) DEFAULT 'ACTIVE'
);
```

**规则条件示例**：
```json
{
  "limit_type": "DAILY_AMOUNT",
  "max_amount": 100000,
  "currency": "CNY"
}
```

### 模型决策记录

每笔交易记录风控模型输出：
- `risk_score`: 0-100 风险评分
- `risk_decision`: 最终决策
- 用于后续模型迭代

---

## 七、总结

本文介绍了智能信用卡系统的架构设计和数据库实践：

1. **微服务架构**：按领域拆分，独立演进
2. **数据库设计**：业务主键、软删除、金额精度
3. **性能优化**：索引、分表、读写分离
4. **AI融合**：风控规则配置化、模型决策可追溯

**下一步**：
- 实现微服务代码
- 集成AI风控模型
- 性能压测

---

## 参考链接

- 项目源码：https://github.com/gorvi/smart-credit-card-system
- 数据库设计：[ER图](../database/ER-diagram.md)

---

**关于作者**：

郜洪伟，10年银行信用卡系统开发经验，PMP认证，正在转型AI独立开发者。关注金融科技、云原生、AI应用落地。

公众号：XXX（待开通）
