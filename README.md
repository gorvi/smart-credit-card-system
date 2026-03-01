# 智能信用卡系统 (Smart Credit Card System)

[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Language](https://img.shields.io/badge/language-Go%2FJava-orange.svg)](https://github.com/gorvi/smart-credit-card-system)
[![Stars](https://img.shields.io/github/stars/gorvi/smart-credit-card-system?style=social)](https://github.com/gorvi/smart-credit-card-system)

> 一个 AI 驱动的云原生信用卡核心系统，融合传统金融风控经验与现代人工智能技术。

## 🌟 项目愿景

由 10 年银行信用卡系统经验 + AI 技术转型实践打造的智能信用卡系统，探索金融科技与人工智能的融合边界。

**核心理念：**
- 🎯 **AI Native**: 不是系统+AI，而是AI驱动的系统
- ☁️ **Cloud Native**: 容器化、微服务、DevOps
- 🔒 **金融级安全**: 符合银行监管要求的风控体系
- 🚀 **快速落地**: 分阶段演进，MVP 3个月可上线

## 📋 功能特性

### 核心能力
- [x] 智能审批：秒批决策，AI评估替代人工审核
- [x] 动态额度：基于行为的实时额度调整
- [x] 实时风控：100ms内完成交易授权
- [x] 智能客服：业务办理Agent，非简单FAQ
- [x] 智能营销：千人千面的权益推荐

### 技术亮点
- 微服务架构：Spring Cloud + Go 混合技术栈
- 实时计算：Flink 流处理 + Kafka 消息队列
- AI模型：风控大脑 + 推荐引擎
- 云原生：Kubernetes + Docker 部署

## 🏗️ 系统架构

```
┌─────────────────────────────────────────────────────────────┐
│                     渠道接入层 (Gateway)                      │
│  App │ 小程序 │ H5 │ 开放API │ 第三方合作                      │
└─────────────────────────────────────────────────────────────┘
                              │
┌─────────────────────────────────────────────────────────────┐
│                     业务中台层                               │
│  客户中心 │ 产品中心 │ 额度中心 │ 交易中心 │ 风控中心         │
└─────────────────────────────────────────────────────────────┘
                              │
┌─────────────────────────────────────────────────────────────┐
│                     AI 智能层                                │
│  智能审批 │ 实时风控 │ 智能客服 │ 智能营销 │ 反欺诈          │
└─────────────────────────────────────────────────────────────┘
```

📖 [查看完整架构文档](docs/architecture/README.md)

## 🚀 快速开始

### 环境要求
- Docker 20.10+
- Docker Compose 2.0+
- Go 1.21+ / Java 17+

### 一键启动
```bash
# 克隆仓库
git clone https://github.com/gorvi/smart-credit-card-system.git
cd smart-credit-card-system

# 启动基础设施
docker-compose up -d

# 运行测试
make test

# 启动服务
make run
```

### API 测试
```bash
# 申请信用卡
curl -X POST http://localhost:8080/api/v1/applications \
  -H "Content-Type: application/json" \
  -d '{
    "name": "张三",
    "id_number": "310***********1234",
    "mobile": "13800138000",
    "income": 20000
  }'
```

## 🧪 测试

### 快速测试
```bash
# 一键运行集成测试
make test-integration
```

### 手动测试步骤
```bash
# 1. 启动服务
make dev

# 2. 初始化数据库
make db-init

# 3. 运行测试脚本
./scripts/test-customer-service.sh
```

### 使用 Postman
1. 导入 `docs/testing/postman-collection.json`
2. 设置环境变量 `baseUrl = http://localhost:8081`
3. 按顺序运行请求

### 单接口测试
```bash
# 健康检查
curl http://localhost:8081/health

# 创建客户
curl -X POST http://localhost:8081/api/v1/customers \
  -H "Content-Type: application/json" \
  -d '{"name":"张三","id_type":"ID_CARD","id_number":"110101199001011234","mobile":"13900139000"}'

# 查询客户
curl http://localhost:8081/api/v1/customers/CUST202403010001

# 查询列表
curl "http://localhost:8081/api/v1/customers?page=1&size=10"
```

## 📁 项目结构

```
smart-credit-card-system/
├── 📁 docs/                    # 文档
│   ├── architecture/           # 架构设计
│   ├── api/                    # API 文档
│   └── deployment/             # 部署指南
├── 📁 src/                     # 源代码
│   ├── gateway/                # 网关服务
│   ├── customer-service/       # 客户中心
│   ├── product-service/        # 产品中心
│   ├── limit-service/          # 额度中心
│   ├── transaction-service/    # 交易中心
│   ├── risk-service/           # 风控中心
│   └── ai-engine/              # AI引擎
├── 📁 infra/                   # 基础设施
│   ├── docker/                 # Docker配置
│   ├── k8s/                    # Kubernetes配置
│   └── terraform/              # 云资源编排
├── 📁 ai-models/               # AI模型
│   ├── fraud-detection/        # 反欺诈模型
│   ├── credit-scoring/         # 信用评分模型
│   └── recommendation/         # 推荐模型
├── 📁 scripts/                 # 脚本工具
├── Makefile                    # 构建脚本
├── docker-compose.yml          # 本地开发环境
└── README.md                   # 本文件
```

## 🛠️ 技术栈

| 层级 | 技术 | 说明 |
|------|------|------|
| 前端 | Flutter/React Native | 跨端App |
| 网关 | Spring Cloud Gateway | 统一接入 |
| 微服务 | Go/Java | 核心Go，业务Java |
| 数据库 | TiDB/OceanBase | 分布式NewSQL |
| 缓存 | Redis | 热点数据 |
| 消息队列 | Kafka | 异步解耦 |
| AI框架 | TensorFlow/PyTorch | 模型训练 |
| 容器 | Kubernetes | 云原生部署 |

## 📖 文档

- [架构设计](docs/architecture/README.md)
- [API文档](docs/api/README.md)
- [部署指南](docs/deployment/README.md)
- [开发规范](docs/development/README.md)
- [AI模型说明](docs/ai-models/README.md)

## 🤝 贡献指南

欢迎贡献代码、提交Issue、分享想法！

1. Fork 本仓库
2. 创建特性分支 (`git checkout -b feature/amazing-feature`)
3. 提交更改 (`git commit -m 'Add amazing feature'`)
4. 推送分支 (`git push origin feature/amazing-feature`)
5. 创建 Pull Request

📖 [查看完整贡献指南](CONTRIBUTING.md)

## 📝 演进路线

- [x] **Phase 1** (MVP): 核心功能跑通
- [ ] **Phase 2** (智能化): AI审批、实时风控上线
- [ ] **Phase 3** (平台化): 开放API、生态运营

查看 [Roadmap](ROADMAP.md) 了解更多。

## 👤 作者

**郜洪伟 (Gao Hongwei)**
- 10年银行信用卡系统经验
- 正在转型AI独立开发者
- 📧 15821828508@163.com

## 📄 许可

[MIT](LICENSE) © 2026 郜洪伟

---

> 💡 **提示**: 本项目用于学习和研究目的，生产环境使用需进行充分测试和安全审计。

⭐ 如果这个项目对你有帮助，请给个 Star！
