import request from '@superapp/uniapp-core/request';

export default {
  myGroupon: (params) =>
    request({
      url: 'activity/groupon/myGroupons',
      method: 'GET',
      params,
    }),
  getGrouponList: (params) =>
    request({
      url: 'activity/groupon',
      method: 'GET',
      params,
    }),
  grouponDetail: (id) =>
    request({
      url: 'activity/groupon/' + id,
      method: 'GET',
    }),
  signList: (params) =>
    request({
      url: 'activity/signin',
      method: 'GET',
      params,
    }),
  signAdd: () =>
    request({
      url: 'activity/signin',
      method: 'POST',
    }),
  replenish: (data) =>
    request({
      url: 'activity/signin/replenish',
      method: 'POST',
      data,
    }),
  activity: (id) =>
    request({
      url: 'activity/activity/' + id,
      method: 'GET',
    }),
  // 秒杀活动列表
  seckillList: (params) =>
    request({
      url: 'seckill',
      method: 'GET',
      params,
      custom: { showError: false },
    }),
  // 秒杀活动详情
  seckillDetail: (id) =>
    request({
      url: 'seckill/' + id,
      method: 'GET',
      custom: { showError: false },
    }),
  // 推三返一活动列表
  r31List: (params) =>
    request({
      url: 'r31/activities',
      method: 'GET',
      params,
    }),
  // 我的返利进度
  r31My: (params) =>
    request({
      url: 'r31/my',
      method: 'GET',
      params,
      custom: {
        auth: true,
      },
    }),
};
