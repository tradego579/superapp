# uniapp-core

## 2026-08-12 更新：已按「方案 B」落地，待本地验证

按下面「2026-08-12 补充」一节分析出的真实依赖图，选了方案 B（整体搬、v1 内置部分
Shopro 电商能力）执行了迁移，这个沙盒环境里能做的静态核查都做完了：

- 已搬进本包：`request/index.js`、`store/*`（含 `cart.js`/`modal.js`，因为
  `store/user.js` 硬依赖 `cart`）、`platform/*`（含 `provider/`）、
  `hooks/{useModal,useGoods}.js`、`helper/*`、`libs/{permission,sdk-h5-weixin}.js`、
  `validate/form.js`、`config/*`、`url/index.js`、`router/index.js`（不含
  `router/utils/`，那个跟 `vite.config.js` 按相对路径强绑定，留在原地）、
  `ui/su-*`（29 个组件）、`api/{app,user,commission,cart,pay,third}.js`
- 包内互相引用已经从 `@/sheep/xxx` 改成了包内相对路径（逐文件按实际目录深度算出来的，
  不是简单字符串替换）
- 包根目录新增 `index.js`：聚合 `$api/$store/$url/$router/$platform/$helper/$zIndex`，
  给 `ui/su-*` 里原来 `import sheep from '@/sheep'` 的写法一个包内等价物用
  （原来的 `ShoproDebug()` 里 `$api.app.pageSync(ROUTES)` 因为依赖 App 自己
  `vite.config.js` 注入的全局变量 `ROUTES`，没有搬进来，留在 App 侧）
- `api/index.js` 只聚合搬进来的 6 个模块；证件照 App 自己的
  `sheep/api/index.js` 在这基础上再合并本地业务接口
  （`activity/category/coupon/data/goods/order/trade/chat/mm/zjz`）
- `apps/photo-idphoto/client-uniapp/sheep/index.js` 改成了"hub"：`...core`
  展开 `@superapp/uniapp-core` 的聚合对象，`$api` 用 App 自己合并过的版本，
  `ShoproInit`/`ShoproDebug`（含 `pageSync`）留在这里
- `client-uniapp/package.json` 加了 `"@superapp/uniapp-core": "file:../../../shared-libs/frontend/uniapp-core"`
- `pages.json` 的 `easycom` 加了 `"custom": { "^su-(.*)": "@superapp/uniapp-core/ui/su-$1/su-$1.vue" }`，
  已经核对过 29 个 `su-*` 组件目录名和文件名一一对应
- 原来 `sheep/` 里已经搬走的目录/文件都删掉了，没有留两份
- 静态核查做了这些：全项目 grep 确认没有指向已删除路径的 `@/sheep/xxx` 残留、
  `uniapp-core` 包内部零残留 `@/sheep`、`package.json`/`pages.json` JSON 合法、
  `node --check` 跑了包里和 `sheep/` 下所有 `.js` 文件（一个「误报」：
  `platform/provider/wechat/index.js` 里三个 `import service from './xxx'`
  用了 uni-app 的条件编译注释 `#ifdef`分平台，`node --check` 不认识这个语法
  会报"重复声明"，这是原样搬过来的既有写法，不是这次改出来的问题）

**这个沙盒环境仍然没法跑 `npm run dev:h5`**（`node_modules` 是 x86_64 装的，这台
是 aarch64，`npm install` 又被网络策略拦住装不了对应架构的包），所以以上都是
「逻辑上应该没问题，import 路径逐条核对过」，但没有被真正的 Vite 编译 + 浏览器
运行验证过。**你在本地机器上需要做的事**：

1. `cd apps/photo-idphoto/client-uniapp && npm install`（把 `@superapp/uniapp-core`
   的 `file:` 依赖装好）
2. `npm run dev:h5`，先看编译报错——最可能出问题的地方是 `su-*` 组件的
   `easycom.custom` 正则有没有生效（如果 `<su-popup>` 之类报"组件未找到"，
   说明 `autoscan`/`custom` 在 node_modules 里的解析行为跟预期不一致，
   需要手动给每个 `su-*` 加一条 `custom` 映射，或者把组件转成
   `uni_modules` 格式）
3. 编译过了之后，手测一遍登录（短信登录/账号登录）、支付调起、拍照/上传，
   确认这三个关键流程跟迁移前行为一致
4. 都没问题的话，这一版 P1 就算落地了；如果想要更干净的通用/业务分层
   （比如把 `commission`/`cart` 从 `store/user.js` 里解耦），按下面
   「方案 A」的思路再往前推一步

---

原始规划（下面是搬家之前的设计草稿，未落地部分已过时）：

从 `apps/photo-idphoto/client-uniapp/sheep/` 抽取出来的、和"证件照"业务无关的通用能力，
发布成一个独立的 npm 包，未来新 App 的 UniApp 工程 `npm install` 它即可获得登录态管理、
请求封装、支付调起、通用 UI 组件这些能力，不用重新写一遍。

## 现状

这一步**还没有真正执行**——`sheep/` 是一整套基于 Shopro 模板的电商框架，体量大
（`api/`、`components/`、`ui/`、`store/`、`platform/`、`router/` 等约 100+ 文件），
组件之间通过 `@/sheep/...` 路径别名相互引用，且和 `pages/` 下的业务页面深度耦合。
在没有 `npm run dev:h5` 实际跑起来验证的情况下，直接搬文件、改 import 风险较高，
容易静默引入构建错误。所以这里先把"具体切哪些目录、按什么顺序切"定下来，
留给下一步在能跑 `npm run dev` 验证的环境里落地（已列入根目录 `docs/开发任务清单.md`）。

## 抽取清单（按走查 sheep/ 目录得出的结论）

**通用能力 —— 建议整体挪进 uniapp-core：**

| 目录/文件 | 内容 | 备注 |
|---|---|---|
| `sheep/request/index.js` | 统一请求封装（拦截器、鉴权头、错误处理） | `request/photo.js` 是证件照专用接口，留在 App 侧 |
| `sheep/store/user.js` `store/app.js` `store/sys.js` `store/index.js` | 登录态、应用配置、系统信息的 Pinia/Vuex store | `store/cart.js` 是电商购物车，看新 App 是否需要，不强制带走 |
| `sheep/platform/pay.js` `platform/share.js` `platform/index.js` `platform/provider/` | 微信/支付宝支付调起、分享适配 | 和 `payment-center` 的 SDK 是两层：这里是端上调起支付 UI，`pkg-payment-sdk` 是服务端调支付网关 |
| `sheep/ui/su-*`（su-popup、su-dialog、su-tabs、su-swiper 等 20+ 组件） | 通用 UI 组件库 | 与业务无关，直接可复用 |
| `sheep/helper/` `sheep/hooks/` | 工具函数、组合式函数 | 通用 |
| `sheep/libs/permission.js` | 摄像头/相册等权限申请封装 | 证件照类 App 大概率都需要，优先级高 |
| `sheep/validate/form.js` | 表单校验 | 通用 |
| `sheep/config/` | 运行时配置读取 | 通用，但要把证件照相关的默认值抽成 App 自己的配置注入 |
| `sheep/scss/` | 基础样式变量、mixin | 通用，`design-tokens` 包可以进一步把颜色/字体拆出来 |

**业务相关 —— 不带走，留在 `apps/photo-idphoto/client-uniapp`：**

| 目录/文件 | 原因 |
|---|---|
| `sheep/api/zjz.js` | "zjz" = 证件照专用接口 |
| `sheep/api/goods.js` `cart.js` `trade.js` `order.js` `coupon.js` `commission.js` 等 | Shopro 电商模板自带的商品/购物车/分销能力，证件照 App 用得上，但不是"多 App 共用"的核心诉求，先留在原地，等第二个 App 真的需要时再评估要不要一起抽 |
| `sheep/components/s-goods-*` `s-order-*` `s-coupon-*` 等业务组件 | 同上 |
| `pages/zjz/`、`static/zjz/` | 证件照页面和素材，明确是业务代码 |

## 建议的落地步骤（写进了根目录 ROADMAP，这里备忘执行细节）

1. 在这个目录下用 `npm init` 建 `package.json`（包名建议 `@superapp/uniapp-core`）
2. 把"通用能力"清单里的目录 `cp` 过来，改造成标准 npm 包导出（`index.js` 汇总导出）
3. `apps/photo-idphoto/client-uniapp` 里 `npm install ../../../shared-libs/frontend/uniapp-core`（本地 `file:` 依赖，等发布私有 registry 后再换版本号）
4. 把 `pages/` 和保留在 `sheep/` 里的业务代码中，原本 `import xxx from '@/sheep/request'` 这类路径，改成 `import xxx from '@superapp/uniapp-core/request'`
5. 跑 `npm run dev:h5`，把编译错误清完、页面走一遍关键流程（登录、支付、拍照/上传）
6. 确认没问题后，把 `sheep/` 里已经挪走的目录删掉，避免两份并存

---

## 2026-08-12 补充：实测走查后，上面这份清单需要修正

按上面的清单动手前，先把 `sheep/` 里每个"通用能力"候选目录的 import 全部走查了一遍
（`grep -rn "@/sheep"`，逐个目录确认它到底依赖了什么）。结论：**这份清单低估了耦合程度，
按"整目录搬 + 改 import"直接做，大概率会在编译或运行时炸，而且这个沙盒环境里
没法跑 `npm run dev:h5` 帮你及时发现（见文末"环境限制"）。所以这一轮没有直接搬文件，
先把走查到的真实依赖图和两条可行路径写下来。**

### 实际耦合图（有 file:line 依据，不是猜的）

Shopro 这套框架的组织方式是一个全局单例：`sheep/index.js` 把 `$api`（含全部业务接口）、
`$store`、`$url`、`$router`、`$platform`、`$helper` 全部挂在一个 `sheep` 对象上导出。
几乎所有"通用能力"候选目录，最终都会经这个单例或彼此的 import 绕回业务层：

| 候选目录 | 实测发现的依赖 | 问题 |
|---|---|---|
| `ui/su-*`（29 个组件） | 其中 24 个组件 `import sheep from '@/sheep'`（如 `su-popup.vue:86`、`su-tabbar.vue:45`），部分还单独 import `@/sheep/hooks/useModal`（`su-navbar.vue:94`）、`@/sheep/config/zIndex.js`（`su-popover.vue:39`） | 不是"纯 UI 组件"，实际上依赖整个聚合对象，等于依赖了 `$api`（含业务接口）、`$store`、`$router` |
| `store/user.js` | `@/sheep/api/user`、`@/sheep/api/commission`（分销，纯电商功能）、`./cart`（购物车 store，纯电商功能） | 登录态管理和"分销""购物车"硬绑在一起 |
| `store/app.js` | `@/sheep/api/app` | app 初始化接口里混了 `scoreShop`（积分商城）、`mplive`（小程序直播）等电商专属字段 |
| `hooks/useModal.js` | `@/sheep/api`（整个聚合，不是单个文件） | 把 `zjz`、`goods`、`trade` 等业务接口也一并引入了，尽管这个 hook 本身只用到 `$api.app.sendSms` |
| `hooks/useGoods.js` | `@/sheep/url` → `@/sheep/store` | 命名和用途本身就偏电商（销量/库存/价格文案格式化） |
| `helper/tools.js` | `@/sheep/router` → `@/sheep/store` + `@/sheep/hooks/useModal` + `@/sheep/helper/throttle` | `helper/` 内部有一条边绕回 `router`，不是纯工具函数集 |
| `request/index.js` | `@/sheep/store` | 请求拦截器要读 token/登录态，逻辑上必须依赖 store |
| `platform/*` | `platform/pay.js` → `@/sheep/api/pay`；`platform/provider/{apple,wechat}/*` → `@/sheep/api/third`、`@/sheep/store` | 支付调起、第三方登录都要读 store + 调 api |
| `libs/permission.js` | 无（只用 `plus`/`uni` 原生 API） | 真正零依赖，可以放心单独搬 |
| `validate/form.js` | `@/sheep/helper/test.js` | 依赖 `helper` 内部一个文件，`helper` 整体搬的话没问题 |

另外，`ui/su-*` 目前能不写 `import` 直接 `<su-popup>` 用，靠的是 `pages.json` 里
`easycom.autoscan: true` 的项目内自动扫描惯例；这个惯例通常**不覆盖 node_modules**。
组件搬进 npm 包之后，大概率需要在 `pages.json` 手动加一条
`easycom.custom` 正则（跟接入 `uview-ui` 那种三方组件库的方式一样），否则页面里的
`<su-xxx>` 会直接找不到组件。

### 为什么现在没有直接动手搬

1. `sheep/` 目前不是"业务代码 + 一批干净的通用文件"，而是一整张互相绕来绕去的依赖图，
   真正零依赖、可以单独搬走且不用改动的只有 `libs/permission.js`（`validate/form.js`
   需要带上 `helper/test.js`，也基本可以，但价值很小，不值得单独做一次迁移）。
2. 其余目录要么直接依赖业务 api（`commission`、`cart`、`scoreShop`），要么通过
   `sheep` 单例间接依赖了整个 api 聚合。整目录搬走，本质上是把业务代码也一起搬进了
   "通用包"，跟这个包的定位矛盾。
3. 这个沙盒环境目前没法验证任何一种做法对不对：Go 编译器没装、`apt`/`go.dev`
   下载都被拦截（403），没法起服务测登录接口；`client-uniapp/node_modules` 是按
   x86_64 装的，这个沙盒是 aarch64，`npm run dev:h5` 直接报
   `Cannot find module @rollup/rollup-linux-arm64-gnu`，而 `npm install` 同样被
   网络策略拦成 403，装不上对应架构的包。也就是说，不管改不改代码，这个环境里
   现在都跑不起来前端 dev server——所以任何"改 import"的操作都没法在这里自证
   没搬坏，只能你在本地（`npm run dev:h5` 能正常跑的机器上）验证。

### 两条可行路径，你决定选哪条

**方案 A（推荐，工作量更大但包的定位更干净）：先拆再搬**

1. 拆 `api/app.js`、`api/user.js`：把 `init`/`sendSms`/`feedback`/`upload`（app.js）、
   `profile`/`accountLogin`/`smsLogin`/`changePassword`/`changeMobile`/`logout` 等登录相关
   （user.js）挪到新文件（比如 `api/app-core.js`、`api/user-core.js`），
   `scoreShop`/`mplive`/`address`/`invoice`/`favorite`/`wallet` 等留在原文件
2. `store/user.js` 去掉对 `cart`、`commission` 的硬依赖——改成登录成功后触发一个
   事件/回调，由 `apps/photo-idphoto` 自己的代码去调 `cart().getList()`，而不是
   写死在 store 里
3. `hooks/useModal.js` 把 `import $api from '@/sheep/api'` 换成
   `import appApi from '@/sheep/api/app-core'`，只拿它需要的 `sendSms`
   （对应新文件名调整）
4. 上面改完，在本地用 `npm run dev:h5` 跑一遍登录、支付、拍照/上传，确认没问题
5. 这时候 `request/store/platform/hooks/helper/validate/config/url/libs/ui` 才是
   真正干净的"通用层"，再整体搬进 `uniapp-core`，`su-*` 记得同步加 `easycom.custom`

**方案 B（更快，但这一版不追求"纯粹跟业务无关"）**

接受 `uniapp-core` v1 里仍然内置一部分 Shopro 电商能力（分销、购物车、积分商城、
钱包、收藏、地址簿……），把 `sheep/` 除了明确是"证件照业务"的部分
（`api/zjz.js`、`api/goods.js`、`api/cart.js`、`api/trade.js`、`api/order.js`、
`api/coupon.js`、`api/commission.js`、`api/mm.js`、`api/chat.js`——`chat.js` 注释里
直接写了"最美电子证件照客服"、`components/s-*` 业务组件、`pages/`、
`router/utils/`——这个和 `vite.config.js` 按相对路径强绑定，留在原地）整体当一个包搬走，
`su-*` 加 `easycom.custom`。下一个 App 如果不是电商类，不调用相关 action/api
就是了；等真的接入第二个 App、看它具体要什么，再回来做方案 A 的瘦身。
这条路径文件量大（覆盖 `sheep/` 下 10+ 个子目录，上百个文件），机械改 import 的
操作量不小，且**必须**在能跑 `npm run dev:h5` 的机器上边改边验证——不建议在这个
连 dev server 都起不来的沙盒环境里裸迁移。

### 环境限制（供参考）

- 这个沙盒里没有 Go 工具链，`apt-get install golang-go` 因为没有 root 权限装不上，
  外网下载（`go.dev`、`golang.org`）也被网络策略拦成 403，`docs/开发任务清单.md`
  P0 里 Go 相关的验证项没法在这里做
- `client-uniapp/node_modules` 是按 x86_64 装的（原始迁移时的产物），这个沙盒是
  aarch64，`npm run dev:h5` 报 `Cannot find module @rollup/rollup-linux-arm64-gnu`；
  `npm install` 同样因为网络策略 403 装不上对应架构的包。你在本地机器上正常
  `rm -rf node_modules package-lock.json && npm install` 一遍应该没有这个问题
  （这是环境差异，不是代码问题）
