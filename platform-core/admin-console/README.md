# 智能证件照 - 独立后台管理系统

基于 Go (go-zero) + Vue 3。证件照业务菜单与功能说明见：

- [docs/智能证件照-后台管理菜单说明.md](../docs/智能证件照-后台管理菜单说明.md)

## 项目结构

```
admin/
├── admin-api/          # Go 后端服务
├── admin-ui/           # Vue 3 前端
├── script/sql/         # 数据库迁移脚本（含 004_photo_menus.sql）
├── Makefile
└── README.md
```

## 技术栈

- 后端：Go + go-zero + GORM + PostgreSQL + Redis
- 前端：Vue 3 + Vite + Element Plus + Pinia

## 菜单结构（证件照）

| 一级 | 二级 |
|------|------|
| 仪表盘 | 制作/用户/收入/失败告警 |
| 证件照业务 | C端用户、规格分类、规格管理、换装素材、制作任务 |
| 会员与交易 | 会员套餐、会员订单、订阅管理 |
| 内容运营 | Banner、用户评价、协议文案、站内信 |
| 支付管理 | 渠道/流水/退款/结算/发票/对账（已有） |
| 系统管理 | 管理员/角色/菜单/权限（已有） |

> 证件照业务页当前为 **本地 Mock CRUD**，便于先定菜单与交互；接入 `admin-api` / `photo-api` 后替换 `views/photo/mock.js`。

## 快速开始

### 1. 环境准备

- Go 1.22+
- Node.js 20+ + pnpm
- PostgreSQL 16
- Redis 7+

### 2. 初始化

```bash
make db-create
make db-init
# 可选：证件照菜单种子
psql -U jishijipu_admin -d jishijipu_admin -f script/sql/004_photo_menus.sql
make deps
```

### 3. 启动

```bash
make api-run   # http://127.0.0.1:9001
make ui-run    # http://127.0.0.1:5174
```

默认账号：`admin` / `123456`

> 证件照 Mock 页面不依赖 API 即可浏览；登录与系统/支付模块仍走 `admin-api`。
