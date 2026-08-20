# 最美电子证件照 · UniApp UI

按 `produce/` 设计稿还原的 C 端界面（当前为 UI 演示，制作/支付未接真实 API）。

## 启动

```bash
cd uniapp
npm install   # 或 bun install
npm run dev:h5
```

## 页面对照

| 设计稿能力 | 路径 |
|------------|------|
| 启动页 | `pages/zjz/splash` |
| 首页 | `pages/zjz/home/index` |
| 图库 | `pages/zjz/gallery/index` |
| 我的 | `pages/zjz/user/index` |
| 其他尺寸 | `pages/zjz/spec/list` |
| 自定义尺寸 | `pages/zjz/spec/custom` |
| 开通会员 | `pages/zjz/member/plans` |
| 订阅管理 | `pages/zjz/member/subscription` |
| 登录 | `pages/zjz/auth/login` |
| 支付确认 / 绑卡流程 | `pages/zjz/pay/*` |
| 银行卡预留手机号 | `pages/zjz/pay/phone` |
| 换底色 / 改KB / 改px | `pages/zjz/tools/*` |

原商城 `pages.json` 已备份为 `pages.shopro.json.bak`。

## 会员支付链路（对标 produce 截图流程）

```
member/plans（选套餐、同意协议）
  → pay/banks（选择银行卡）
  → pay/realname（实名：姓名+身份证，底部弹层样式）
  → pay/bind（确认卡号 + 授权协议勾选，立即绑定）
  → pay/phone（银行预留手机号确认，下一步）
  → pay/confirm（收银台 ¥0.01，确定）
  → 回退 member/plans 弹「开通成功」→ 我的（已入会员）
```
