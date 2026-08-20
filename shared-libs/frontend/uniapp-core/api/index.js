import app from './app';
import user from './user';
import commission from './commission';
import cart from './cart';
import pay from './pay';
import third from './third';

// 注意：这里只聚合"通用能力"依赖到的 api 模块（登录态/支付/第三方登录/分销/购物车）。
// 业务专属接口（zjz、goods、trade、order、coupon、category、activity、data、chat、mm）
// 留在各 App 自己的 sheep/api/ 下，由 App 自己的 sheep/api/index.js 在这份聚合基础上
// 再合并进去，详见 apps/photo-idphoto/client-uniapp/sheep/api/index.js 的写法。
export default {
  app,
  user,
  commission,
  cart,
  pay,
  third,
};
