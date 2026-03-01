-- 智能信用卡系统种子数据
-- 用于开发和测试环境

USE credit_card;

-- ============================================
-- 1. 插入测试客户
-- ============================================
INSERT INTO customers (customer_id, name, id_type, id_number, mobile, email, occupation, annual_income, risk_level, status) VALUES
('CUST202403010001', '张三', 'ID_CARD', '310101198501011234', '13800138001', 'zhangsan@example.com', 'SOFTWARE_ENGINEER', 300000.00, 'NORMAL', 'ACTIVE'),
('CUST202403010002', '李四', 'ID_CARD', '310101199002022345', '13800138002', 'lisi@example.com', 'PRODUCT_MANAGER', 500000.00, 'LOW', 'ACTIVE'),
('CUST202403010003', '王五', 'ID_CARD', '310101198803033456', '13800138003', 'wangwu@example.com', 'TEACHER', 150000.00, 'NORMAL', 'ACTIVE'),
('CUST202403010004', '赵六', 'ID_CARD', '310101199504044567', '13800138004', 'zhaoliu@example.com', 'SALES', 200000.00, 'HIGH', 'ACTIVE');

-- ============================================
-- 2. 插入客户地址
-- ============================================
INSERT INTO customer_addresses (customer_id, address_type, province, city, district, detail, postal_code, is_default) VALUES
('CUST202403010001', 'HOME', '上海', '上海市', '浦东新区', '张江高科技园区碧波路123号', '201203', 1),
('CUST202403010001', 'WORK', '上海', '上海市', '浦东新区', '陆家嘴金融中心456号', '200120', 0),
('CUST202403010002', 'HOME', '北京', '北京市', '海淀区', '中关村大街789号', '100080', 1),
('CUST202403010003', 'HOME', '广州', '广州市', '天河区', '珠江新城路101号', '510623', 1);

-- ============================================
-- 3. 插入测试卡片
-- ============================================
INSERT INTO cards (card_id, customer_id, product_code, card_number, cvv, card_type, card_level, status, expire_date, open_date) VALUES
('CARD202403010001', 'CUST202403010001', 'PLATINUM_VISA', '6222123456780001', '123', 'CREDIT', 'PLATINUM', 'ACTIVE', '2029-03-01', '2024-03-01'),
('CARD202403010002', 'CUST202403010001', 'GOLD_UNIONPAY', '6222123456780002', '456', 'CREDIT', 'GOLD', 'ACTIVE', '2029-03-01', '2024-03-01'),
('CARD202403010003', 'CUST202403010002', 'PLATINUM_VISA', '6222123456780003', '789', 'CREDIT', 'PLATINUM', 'ACTIVE', '2029-03-01', '2024-02-15'),
('CARD202403010004', 'CUST202403010003', 'STANDARD_UNIONPAY', '6222123456780004', '012', 'CREDIT', 'STANDARD', 'ACTIVE', '2029-03-01', '2024-01-20'),
('CARD202403010005', 'CUST202403010004', 'GOLD_UNIONPAY', '6222123456780005', '345', 'CREDIT', 'GOLD', 'FROZEN', '2029-03-01', '2024-02-01');

-- ============================================
-- 4. 插入卡片账户
-- ============================================
INSERT INTO card_accounts (account_id, card_id, currency, total_limit, cash_limit, used_limit, available_limit, min_payment, status) VALUES
('ACCT202403010001', 'CARD202403010001', 'CNY', 50000.00, 25000.00, 5000.00, 45000.00, 500.00, 'ACTIVE'),
('ACCT202403010002', 'CARD202403010002', 'CNY', 30000.00, 15000.00, 2000.00, 28000.00, 200.00, 'ACTIVE'),
('ACCT202403010003', 'CARD202403010003', 'CNY', 100000.00, 50000.00, 15000.00, 85000.00, 1500.00, 'ACTIVE'),
('ACCT202403010004', 'CARD202403010004', 'CNY', 20000.00, 10000.00, 0.00, 20000.00, 0.00, 'ACTIVE'),
('ACCT202403010005', 'CARD202403010005', 'CNY', 30000.00, 15000.00, 8000.00, 22000.00, 800.00, 'ACTIVE');

-- ============================================
-- 5. 插入交易记录
-- ============================================
INSERT INTO transactions (transaction_id, card_id, account_id, transaction_type, entry_type, amount, currency, merchant_name, merchant_category, status, created_at) VALUES
('TXN202403010001', 'CARD202403010001', 'ACCT202403010001', 'PURCHASE', 'DEBIT', 2999.00, 'CNY', 'Apple Store', 'ELECTRONICS', 'COMPLETED', '2024-03-01 10:30:00'),
('TXN202403010002', 'CARD202403010001', 'ACCT202403010001', 'PURCHASE', 'DEBIT', 588.00, 'CNY', '海底捞火锅', 'RESTAURANT', 'COMPLETED', '2024-03-01 19:45:00'),
('TXN202403010003', 'CARD202403010002', 'ACCT202403010002', 'PURCHASE', 'DEBIT', 128.00, 'CNY', '星巴克', 'FOOD_BEVERAGE', 'COMPLETED', '2024-03-02 08:30:00'),
('TXN202403010004', 'CARD202403010003', 'ACCT202403010003', 'PURCHASE', 'DEBIT', 8999.00, 'CNY', '京东商城', 'RETAIL', 'COMPLETED', '2024-03-02 14:20:00'),
('TXN202403010005', 'CARD202403010004', 'ACCT202403010004', 'PURCHASE', 'DEBIT', 256.00, 'CNY', '沃尔玛', 'SUPERMARKET', 'COMPLETED', '2024-03-03 16:00:00');

-- ============================================
-- 6. 插入账单
-- ============================================
INSERT INTO statements (statement_id, card_id, account_id, statement_month, bill_date, due_date, opening_balance, new_charges, payments, closing_balance, min_payment, status) VALUES
('STM202403010001', 'CARD202403010001', 'ACCT202403010001', '202403', '2024-03-05', '2024-03-25', 2000.00, 3587.00, 2000.00, 3587.00, 358.70, 'UNPAID'),
('STM202402010001', 'CARD202403010001', 'ACCT202403010001', '202402', '2024-02-05', '2024-02-25', 0.00, 2000.00, 0.00, 2000.00, 200.00, 'PAID'),
('STM202403010002', 'CARD202403010002', 'ACCT202403010002', '202403', '2024-03-10', '2024-03-30', 500.00, 1500.00, 500.00, 1500.00, 150.00, 'UNPAID');

-- ============================================
-- 7. 插入风控规则
-- ============================================
INSERT INTO risk_rules (rule_name, rule_code, rule_type, description, conditions, action, priority, status) VALUES
('单笔限额5万', 'LIMIT_SINGLE_50K', 'LIMIT', '单笔交易金额不超过5万元', '{"limit_type": "SINGLE_AMOUNT", "max_amount": 50000, "currency": "CNY"}', 'DECLINE', 10, 'ACTIVE'),
('日累计限额10万', 'LIMIT_DAILY_100K', 'LIMIT', '单日累计交易金额不超过10万元', '{"limit_type": "DAILY_AMOUNT", "max_amount": 100000, "currency": "CNY"}', 'DECLINE', 20, 'ACTIVE'),
('境外交易提醒', 'GEO_OVERSEAS_ALERT', 'GEO', '境外交易需要额外验证', '{"merchant_country": "!CN"}', 'CHALLENGE', 50, 'ACTIVE'),
('高频交易检测', 'VELOCITY_HIGH_FREQ', 'VELOCITY', '1小时内超过5笔交易触发风控', '{"time_window": 3600, "max_count": 5}', 'REVIEW', 30, 'ACTIVE');

-- ============================================
-- 8. 插入风控名单
-- ============================================
INSERT INTO risk_blacklist (blacklist_type, entity_type, entity_value, reason, source, risk_level, expire_date) VALUES
('BLACK', 'CARD', '6222999999999999', '涉嫌欺诈交易', 'SYSTEM', 'HIGH', '2025-03-01 00:00:00'),
('GRAY', 'IP', '192.168.1.100', '异常登录行为', 'MANUAL', 'MEDIUM', '2024-06-01 00:00:00'),
('WHITE', 'CUSTOMER', 'CUST202403010002', 'VIP客户白名单', 'MANUAL', 'LOW', NULL);
