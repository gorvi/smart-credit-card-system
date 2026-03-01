-- 智能信用卡系统数据库迁移脚本
-- 版本: v0.1.0
-- 创建时间: 2026-03-01

-- ============================================
-- 1. 创建数据库
-- ============================================
CREATE DATABASE IF NOT EXISTS credit_card 
    DEFAULT CHARACTER SET utf8mb4 
    DEFAULT COLLATE utf8mb4_unicode_ci;

USE credit_card;

-- ============================================
-- 2. 客户相关表
-- ============================================

-- 客户信息表
CREATE TABLE IF NOT EXISTS customers (
    customer_id         VARCHAR(32) PRIMARY KEY COMMENT '客户ID',
    name                VARCHAR(100) NOT NULL COMMENT '客户姓名',
    id_type             VARCHAR(20) NOT NULL DEFAULT 'ID_CARD' COMMENT '证件类型',
    id_number           VARCHAR(18) NOT NULL COMMENT '证件号码',
    mobile              VARCHAR(20) NOT NULL COMMENT '手机号',
    email               VARCHAR(100) COMMENT '邮箱',
    occupation          VARCHAR(50) COMMENT '职业',
    annual_income       DECIMAL(15,2) COMMENT '年收入',
    risk_level          VARCHAR(20) DEFAULT 'NORMAL' COMMENT '风险等级',
    status              VARCHAR(20) DEFAULT 'ACTIVE' COMMENT '状态',
    created_at          DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at          DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    
    INDEX idx_mobile (mobile),
    INDEX idx_id_number (id_number),
    INDEX idx_status (status),
    INDEX idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='客户信息表';

-- 客户地址表
CREATE TABLE IF NOT EXISTS customer_addresses (
    address_id          BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY COMMENT '地址ID',
    customer_id         VARCHAR(32) NOT NULL COMMENT '客户ID',
    address_type        VARCHAR(20) NOT NULL COMMENT '地址类型',
    province            VARCHAR(50) NOT NULL COMMENT '省份',
    city                VARCHAR(50) NOT NULL COMMENT '城市',
    district            VARCHAR(50) COMMENT '区县',
    detail              VARCHAR(200) NOT NULL COMMENT '详细地址',
    postal_code         VARCHAR(10) COMMENT '邮编',
    is_default          TINYINT(1) DEFAULT 0 COMMENT '是否默认',
    created_at          DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at          DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    INDEX idx_customer_id (customer_id),
    INDEX idx_address_type (address_type),
    FOREIGN KEY (customer_id) REFERENCES customers(customer_id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='客户地址表';

-- ============================================
-- 3. 卡片相关表
-- ============================================

-- 卡片信息表
CREATE TABLE IF NOT EXISTS cards (
    card_id             VARCHAR(32) PRIMARY KEY COMMENT '卡片ID',
    customer_id         VARCHAR(32) NOT NULL COMMENT '客户ID',
    product_code        VARCHAR(20) NOT NULL COMMENT '产品代码',
    card_number         VARCHAR(19) NOT NULL COMMENT '卡号',
    cvv                 VARCHAR(4) COMMENT 'CVV',
    card_type           VARCHAR(20) NOT NULL DEFAULT 'CREDIT' COMMENT '卡片类型',
    card_level          VARCHAR(20) DEFAULT 'STANDARD' COMMENT '卡片等级',
    status              VARCHAR(20) DEFAULT 'PENDING' COMMENT '状态',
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

-- 卡片账户表
CREATE TABLE IF NOT EXISTS card_accounts (
    account_id          VARCHAR(32) PRIMARY KEY COMMENT '账户ID',
    card_id             VARCHAR(32) NOT NULL COMMENT '卡片ID',
    currency            VARCHAR(3) NOT NULL DEFAULT 'CNY' COMMENT '币种',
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

-- ============================================
-- 4. 交易相关表
-- ============================================

-- 交易记录表
CREATE TABLE IF NOT EXISTS transactions (
    transaction_id      VARCHAR(32) PRIMARY KEY COMMENT '交易ID',
    card_id             VARCHAR(32) NOT NULL COMMENT '卡片ID',
    account_id          VARCHAR(32) NOT NULL COMMENT '账户ID',
    transaction_type    VARCHAR(20) NOT NULL COMMENT '交易类型',
    entry_type          VARCHAR(10) NOT NULL COMMENT '借贷方向',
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
    risk_decision       VARCHAR(20) COMMENT '风控决策',
    status              VARCHAR(20) DEFAULT 'PENDING' COMMENT '状态',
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

-- 账单表
CREATE TABLE IF NOT EXISTS statements (
    statement_id        VARCHAR(32) PRIMARY KEY COMMENT '账单ID',
    card_id             VARCHAR(32) NOT NULL COMMENT '卡片ID',
    account_id          VARCHAR(32) NOT NULL COMMENT '账户ID',
    statement_month     VARCHAR(6) NOT NULL COMMENT '账单月份',
    bill_date           DATE NOT NULL COMMENT '账单日',
    due_date            DATE NOT NULL COMMENT '到期还款日',
    opening_balance     DECIMAL(15,2) DEFAULT 0 COMMENT '上期账单金额',
    new_charges         DECIMAL(15,2) DEFAULT 0 COMMENT '本期新消费',
    payments            DECIMAL(15,2) DEFAULT 0 COMMENT '本期还款',
    credits             DECIMAL(15,2) DEFAULT 0 COMMENT '本期退款',
    fees                DECIMAL(15,2) DEFAULT 0 COMMENT '本期费用',
    interest            DECIMAL(15,2) DEFAULT 0 COMMENT '本期利息',
    closing_balance     DECIMAL(15,2) NOT NULL COMMENT '本期账单金额',
    min_payment         DECIMAL(15,2) NOT NULL COMMENT '最低还款额',
    status              VARCHAR(20) DEFAULT 'UNPAID' COMMENT '状态',
    created_at          DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at          DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    INDEX idx_card_id (card_id),
    INDEX idx_statement_month (statement_month),
    INDEX idx_due_date (due_date),
    INDEX idx_status (status),
    UNIQUE KEY uk_card_month (card_id, statement_month),
    FOREIGN KEY (card_id) REFERENCES cards(card_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='账单表';

-- 还款记录表
CREATE TABLE IF NOT EXISTS repayments (
    repayment_id        VARCHAR(32) PRIMARY KEY COMMENT '还款ID',
    statement_id        VARCHAR(32) COMMENT '关联账单ID',
    card_id             VARCHAR(32) NOT NULL COMMENT '卡片ID',
    repayment_type      VARCHAR(20) NOT NULL COMMENT '还款类型',
    amount              DECIMAL(15,2) NOT NULL COMMENT '还款金额',
    currency            VARCHAR(3) DEFAULT 'CNY' COMMENT '币种',
    payment_method      VARCHAR(20) NOT NULL COMMENT '还款方式',
    payment_source      VARCHAR(100) COMMENT '还款来源账号',
    status              VARCHAR(20) DEFAULT 'PROCESSING' COMMENT '状态',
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

-- ============================================
-- 5. 风控相关表
-- ============================================

-- 风控规则表
CREATE TABLE IF NOT EXISTS risk_rules (
    rule_id             BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    rule_name           VARCHAR(100) NOT NULL COMMENT '规则名称',
    rule_code           VARCHAR(50) NOT NULL UNIQUE COMMENT '规则代码',
    rule_type           VARCHAR(20) NOT NULL COMMENT '规则类型',
    description         VARCHAR(500) COMMENT '规则描述',
    conditions          JSON NOT NULL COMMENT '规则条件',
    action              VARCHAR(20) NOT NULL DEFAULT 'DECLINE' COMMENT '动作',
    priority            INT DEFAULT 100 COMMENT '优先级',
    status              VARCHAR(20) DEFAULT 'ACTIVE' COMMENT '状态',
    effective_date      DATE COMMENT '生效日期',
    expire_date         DATE COMMENT '失效日期',
    created_by          VARCHAR(50) COMMENT '创建人',
    created_at          DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at          DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    INDEX idx_rule_type (rule_type),
    INDEX idx_status (status),
    INDEX idx_priority (priority)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='风控规则表';

-- 风控名单表
CREATE TABLE IF NOT EXISTS risk_blacklist (
    blacklist_id        BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    blacklist_type      VARCHAR(20) NOT NULL COMMENT '名单类型',
    entity_type         VARCHAR(20) NOT NULL COMMENT '实体类型',
    entity_value        VARCHAR(100) NOT NULL COMMENT '实体值',
    reason              VARCHAR(500) COMMENT '列入原因',
    source              VARCHAR(50) COMMENT '来源',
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
