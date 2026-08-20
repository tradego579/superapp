import core from '@superapp/uniapp-core/api';
import activity from './activity';
import category from './category';
import coupon from './coupon';
import data from './data';
import goods from './goods';
import order from './order';
import trade from './trade';
import chat from './chat';
import mm from './mm';
import zjz from './zjz';

// 通用部分（app/user/commission/cart/pay/third）来自 @superapp/uniapp-core，
// 剩下这些是证件照 App 自己的业务接口，没有搬进共享包，见
// shared-libs/frontend/uniapp-core/README.md「2026-08-12 补充」一节的说明。
export default {
  ...core,
  activity,
  category,
  coupon,
  data,
  goods,
  order,
  trade,
  chat,
  mm,
  zjz,
};
