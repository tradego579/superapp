# Shopro-UniApp → jishijipu-platform mall-api 迁移映射

## 基础配置

环境变量见 `.env.development` / `.env.production`（说明 `ENV.md`）：
```ini
# 开发 → 本机 Gateway
SHOPRO_DEV_BASE_URL = http://localhost:8080
# 生产构建 → 部署机 Gateway
SHOPRO_BASE_URL = http://114.215.180.117:19780
SHOPRO_API_PATH = /shop/api/
```

最终请求示例：
- 前端 `goods/goods/1` → `GET {baseUrl}/shop/api/goods/goods/1`

## 响应格式

Go 后端已统一返回：
```json
{ "error": 0, "data": {}, "msg": "" }
```
前端 `sheep/request/index.js` 中的 `{error,data,msg}` 拦截逻辑**无需修改**。

## API 映射表（第一期 MVP）

| 前端原接口（sheep/api） | 方法 | Go 后端接口 | 状态 |
|----------------------|------|------------|------|
| `app.init()` | GET | `/shop/api/init` | ✅ 已实现 |
| `goods.list()` | GET | `/shop/api/goods/goods` | ✅ 已实现 |
| `goods.detail(id)` | GET | `/shop/api/goods/goods/:id` | ✅ 已实现 |
| `goods.ids()` | GET | `/shop/api/goods/goods/ids` | ✅ 已实现 |
| `category` | GET | `/shop/api/category` | ✅ 已实现 |
| `cart.list()` | GET | `/shop/api/cart` | ✅ 已实现 |
| `cart.append/update()` | POST | `/shop/api/cart` | ✅ 已实现 |
| `cart.delete(ids)` | DELETE | `/shop/api/cart/:ids` | ✅ 已实现 |
| `user.address.list()` | GET | `/shop/api/user/address` | ✅ 已实现 |
| `user.address.create()` | POST | `/shop/api/user/address` | ✅ 已实现 |
| `user.address.detail(id)` | GET | `/shop/api/user/address/:id` | ✅ 已实现 |
| `user.address.update(id)` | PUT | `/shop/api/user/address/:id` | ✅ 已实现 |
| `user.address.delete(id)` | DELETE | `/shop/api/user/address/:id` | ✅ 已实现 |
| `user.address.default()` | GET | `/shop/api/user/address/default` | ✅ 已实现 |
| `order.calc()` | POST | `/shop/api/order/order/calc` | ✅ 已实现 |
| `order.create()` | POST | `/shop/api/order/order/create` | ✅ 已实现 |
| `order.coupons()` | POST | `/shop/api/order/order/coupons` | ✅ 已实现 |
| `order.list()` | GET | `/shop/api/order/order` | ✅ 已实现 |
| `order.detail(id)` | GET | `/shop/api/order/order/:id` | ✅ 已实现 |
| `order.cancel(id)` | PUT | `/shop/api/order/order/cancel/:id` | ✅ 已实现 |
| `order.confirm(id)` | PUT | `/shop/api/order/order/confirm/:id` | ✅ 已实现 |
| `pay.prepay()` | POST | `/shop/api/pay/prepay` | ✅ 已实现 |
| `pay.notify` | POST | `/shop/api/pay/notify` | ✅ 已实现 |

## 后台管理接口（复用 gateway + mall-api）

| 功能 | 方法 | 接口 |
|------|------|------|
| 商城配置详情 | GET | `/api/admin/mall/config` |
| 商城配置保存 | POST | `/api/admin/mall/config` |
| 商品列表 | GET | `/api/admin/mall/goods` |
| 商品创建 | POST | `/api/admin/mall/goods` |
| 商品详情 | GET | `/api/admin/mall/goods/:id` |
| 商品更新 | PUT | `/api/admin/mall/goods/:id` |
| 订单列表 | GET | `/api/admin/mall/orders` |
| 订单详情 | GET | `/api/admin/mall/orders/:id` |
| 订单发货 | POST | `/api/admin/mall/orders/:id/ship` |

## 尚未实现（第二、三、四期）

- 优惠券：`coupon/list`、`coupon/detail`、`coupon/get`、`coupon/listByGoods`
- 营销活动：`activity/*`、`groupon/*`、`seckill/*`、`signin/*`
- 售后：`order/aftersale/*`
- 评价：`goods/comment/*`
- 用户资产：`wallet/*`、`trade/*`、`withdraw/*`
- 分销：`commission/*`
- 客服：`chat/*`
- 文件上传：`file/api/upload`

## 字段兼容说明

1. 金额字段保持元为单位（与 PHP 一致），但后端内部使用分计算。
2. SKU 字段 `goods_sku_price_id` 对应 `mall_product_skus.id`。
3. 订单状态字段保持字符串：`unpaid/paid/pending/shipped/received/completed/closed/cancelled`。
4. 商品图片字段 `images` 为数组，与前端组件一致。
