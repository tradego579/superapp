import request from '@superapp/uniapp-core/request';

export default {
  // 我的零售额度 + 批发券 + 活动时段
  me: () =>
    request({
      url: 'mm/retail/me',
      method: 'GET',
      custom: { showLoading: false, showError: false, auth: false },
    }),

  // 批发券余额汇总（对标 ych_sale get_coupon_balance）
  couponBalance: () =>
    request({
      url: 'mm/retail/coupon/balance',
      method: 'GET',
      custom: { showLoading: false, auth: true },
    }),

  // 批发券列表 type=all|unused|used（对标 ych_sale get_coupon_list）
  couponList: (params) =>
    request({
      url: 'mm/retail/coupons',
      method: 'GET',
      params,
      custom: { showLoading: false, auth: true },
    }),

  // 零售商品列表（复用 goods 列表，前端按 is_retail 过滤）
  retailProducts: (params) =>
    request({
      url: 'goods/goods',
      method: 'GET',
      params,
      custom: { showLoading: false, showError: false },
    }),

  // ---- M2 批发 ----
  wholesalePrecheck: () =>
    request({
      url: 'mm/wholesale/precheck',
      method: 'GET',
      custom: { showLoading: false, auth: true },
    }),
  wholesaleProducts: (params) =>
    request({
      url: 'mm/wholesale/products',
      method: 'GET',
      params,
      custom: { showLoading: false, auth: true },
    }),
  signContract: (data) =>
    request({
      url: 'mm/wholesale/contract',
      method: 'POST',
      data,
      custom: { auth: true, loadingMsg: '签署中' },
    }),
  createWholesaleOrder: (data) =>
    request({
      url: 'mm/wholesale/order',
      method: 'POST',
      data,
      custom: { auth: true, loadingMsg: '下单中' },
    }),

  // ---- M2 寄售 ----
  consignList: (params) =>
    request({
      url: 'mm/consign/list',
      method: 'GET',
      params,
      custom: { showLoading: false, auth: true },
    }),
  consignDetail: (id) =>
    request({
      url: `mm/consign/${id}`,
      method: 'GET',
      custom: { auth: true },
    }),
  consignExtend: (id) =>
    request({
      url: `mm/consign/${id}/extend`,
      method: 'POST',
      custom: { auth: true, loadingMsg: '延期中' },
    }),
  consignRenew: (id) =>
    request({
      url: `mm/consign/${id}/renew`,
      method: 'POST',
      custom: { auth: true, loadingMsg: '处理中' },
    }),
  consignShip: (id) =>
    request({
      url: `mm/consign/${id}/ship`,
      method: 'POST',
      custom: { auth: true, loadingMsg: '处理中' },
    }),

  // ---- M3 推广发薪 ----
  promoteMe: () =>
    request({
      url: 'mm/promote/me',
      method: 'GET',
      custom: { showLoading: false, auth: true },
    }),
  promoteBind: (data) =>
    request({
      url: 'mm/promote/bind',
      method: 'POST',
      data,
      custom: { auth: true, loadingMsg: '绑定中' },
    }),
  promoteDirect: (params) =>
    request({
      url: 'mm/promote/direct',
      method: 'GET',
      params,
      custom: { showLoading: false, auth: true },
    }),
  promotePeriod: () =>
    request({
      url: 'mm/promote/period',
      method: 'GET',
      custom: { showLoading: false, auth: true },
    }),
  promotePayroll: (params) =>
    request({
      url: 'mm/promote/payroll',
      method: 'GET',
      params,
      custom: { showLoading: false, auth: true },
    }),

  // ---- 员工体系（对标 ych_sale wholesaleRetail/promotion）----
  staffPromotion: () =>
    request({
      url: 'mm/staff/promotion',
      method: 'GET',
      custom: { showLoading: false, auth: true },
    }),
  staffMe: () =>
    request({
      url: 'mm/staff/me',
      method: 'GET',
      custom: { showLoading: false, auth: true },
    }),
  staffList: (params) =>
    request({
      url: 'mm/staff/list',
      method: 'GET',
      params,
      custom: { showLoading: false, auth: true },
    }),

  // ---- M4 资产 ----
  assetMe: () =>
    request({
      url: 'mm/asset/me',
      method: 'GET',
      custom: { showLoading: false, auth: true },
    }),
  assetLedgers: (params) =>
    request({
      url: 'mm/asset/ledgers',
      method: 'GET',
      params,
      custom: { showLoading: false, auth: true },
    }),
  assetExchange: (data) =>
    request({
      url: 'mm/asset/exchange',
      method: 'POST',
      data,
      custom: { auth: true, loadingMsg: '兑换中' },
    }),
  assetExchanges: (params) =>
    request({
      url: 'mm/asset/exchanges',
      method: 'GET',
      params,
      custom: { showLoading: false, auth: true },
    }),
  assetBind: (data) =>
    request({
      url: 'mm/asset/bind',
      method: 'POST',
      data,
      custom: { auth: true, loadingMsg: '绑定中' },
    }),
  assetRedeem: (data) =>
    request({
      url: 'mm/asset/redeem',
      method: 'POST',
      data,
      custom: { auth: true, loadingMsg: '兑换中' },
    }),
  assetRedeems: (params) =>
    request({
      url: 'mm/asset/redeems',
      method: 'GET',
      params,
      custom: { showLoading: false, auth: true },
    }),
  assetWithdrawApply: (data) =>
    request({
      url: 'mm/asset/withdraw/apply',
      method: 'POST',
      data,
      custom: { auth: true, loadingMsg: '提交中' },
    }),
  assetWithdraws: (params) =>
    request({
      url: 'mm/asset/withdraws',
      method: 'GET',
      params,
      custom: { showLoading: false, auth: true },
    }),

  // ---- uni_ad 刷广告任务中心 ----
  uniAdCenter: () =>
    request({
      url: 'mm/uni-ad/center',
      method: 'GET',
      custom: { showLoading: false, showError: false, auth: false },
    }),
  uniAdVideoInfo: (data) =>
    request({
      url: 'mm/uni-ad/video/info',
      method: 'POST',
      data,
      custom: { auth: true, loadingMsg: '加载广告' },
    }),
  uniAdVideoComplete: (data) =>
    request({
      url: 'mm/uni-ad/video/complete',
      method: 'POST',
      data,
      custom: { auth: true, showLoading: false },
    }),
  uniAdRewards: (params) =>
    request({
      url: 'mm/uni-ad/rewards',
      method: 'GET',
      params,
      custom: { showLoading: false, auth: true },
    }),
};
