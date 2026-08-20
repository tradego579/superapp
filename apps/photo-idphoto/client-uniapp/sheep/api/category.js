import request from '@superapp/uniapp-core/request';

export default {
  list: (params) =>
    request({
      url: 'category',
      method: 'GET',
      params,
    }),
};
