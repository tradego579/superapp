import request from '@superapp/uniapp-core/request';

export default {
  // 兼容旧 Shopro Socket 客服（Go 侧已停用）
  unifiedToken: () =>
    request({
      url: 'unifiedToken',
      custom: {
        showError: false,
        showLoading: false,
      },
    }),

  // 最美电子证件照客服：配置 / 留言
  csConfig: () =>
    request({
      url: 'mm/cs/config',
      custom: { showLoading: false, showError: false },
    }),
  csSubmitTicket: (data) =>
    request({
      url: 'mm/cs/ticket',
      method: 'POST',
      data,
    }),
  csTickets: (params) =>
    request({
      url: 'mm/cs/tickets',
      params,
      custom: { showLoading: false, showError: false },
    }),
};
