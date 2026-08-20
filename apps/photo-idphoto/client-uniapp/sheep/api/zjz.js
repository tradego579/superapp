import { photoRequest, photoUpload, setPhotoSession, clearPhotoSession, getPhotoUser, getPhotoToken } from '@/sheep/request/photo';

export const zjzAuth = {
  sendSms: (mobile) => photoRequest({ url: '/api/v1/auth/sms/send', method: 'POST', data: { mobile } }),
  smsLogin: (mobile, code) =>
    photoRequest({ url: '/api/v1/auth/sms/login', method: 'POST', data: { mobile, code }, showLoading: true }).then(
      (data) => {
        setPhotoSession({
          token: data.token,
          user: {
            id: String(data.user?.id || ''),
            name: data.user?.nickname || '用户',
            mobile: data.user?.mobile,
            isVip: false,
            expire: '',
          },
        });
        return data;
      },
    ),
  oneClick: (mobile) =>
    photoRequest({
      url: '/api/v1/auth/oneclick/login',
      method: 'POST',
      data: { mobile, source: 'sim' },
      showLoading: true,
    }).then((data) => {
      setPhotoSession({
        token: data.token,
        user: {
          id: String(data.user?.id || ''),
          name: data.user?.nickname || '用户',
          mobile: data.user?.mobile,
          isVip: false,
          expire: '',
        },
      });
      return data;
    }),
  wxLogin: (code) =>
    photoRequest({ url: '/api/v1/auth/wx/login', method: 'POST', data: { code }, showLoading: true }).then((data) => {
      setPhotoSession({
        token: data.token,
        user: {
          id: String(data.user?.id || ''),
          name: data.user?.nickname || '微信用户',
          mobile: data.user?.mobile,
          isVip: false,
          expire: '',
        },
      });
      return data;
    }),
  logout: () => clearPhotoSession(),
  profile: () => photoRequest({ url: '/api/v1/user/profile', auth: true }),
};

export const zjzSpec = {
  categories: () => photoRequest({ url: '/api/v1/specs/categories' }),
  list: (params = {}) =>
    photoRequest({
      url: '/api/v1/specs',
      data: params,
    }),
};

export const zjzMember = {
  plans: () => photoRequest({ url: '/api/v1/member/plans' }),
  me: () => photoRequest({ url: '/api/v1/member/me', auth: true, showError: false }),
  subscription: () => photoRequest({ url: '/api/v1/member/subscription', auth: true }),
  cancel: () => photoRequest({ url: '/api/v1/member/subscription/cancel', method: 'POST', auth: true, showLoading: true }),
};

export const zjzOrder = {
  list: () => photoRequest({ url: '/api/v1/orders', auth: true, showError: false }),
  create: (planCode, channel) =>
    photoRequest({
      url: '/api/v1/orders',
      method: 'POST',
      data: { planCode, channel },
      auth: true,
      showLoading: true,
    }),
  get: (id) => photoRequest({ url: `/api/v1/orders/${id}`, auth: true, showError: false }),
  sync: (id) =>
    photoRequest({
      url: `/api/v1/orders/${id}/sync`,
      method: 'POST',
      data: {},
      auth: true,
      showError: false,
    }),
  pay: (id, payload = {}) =>
    photoRequest({
      url: `/api/v1/orders/${id}/pay`,
      method: 'POST',
      data: payload,
      auth: true,
      showLoading: true,
    }),
};

export const zjzPay = {
  banks: () => photoRequest({ url: '/api/v1/pay/banks' }),
  prebind: (data) => photoRequest({ url: '/api/v1/pay/protocol/prebind', method: 'POST', data, auth: true }),
  confirm: (data) =>
    photoRequest({ url: '/api/v1/pay/protocol/confirm', method: 'POST', data, auth: true, showLoading: true }),
};

export const zjzContent = {
  banners: () => photoRequest({ url: '/api/v1/content/banners' }),
  scenarios: () => photoRequest({ url: '/api/v1/content/scenarios' }),
  agreement: (type) => photoRequest({ url: `/api/v1/content/agreements/${type}` }),
  version: () => photoRequest({ url: '/api/v1/version/check', showError: false }),
};

export const zjzUpload = {
  file: (filePathOrDataURL) => photoUpload(filePathOrDataURL),
};

export const zjzPhoto = {
  records: () => photoRequest({ url: '/api/v1/photo/records', auth: true, showError: false }),
  remove: (id) => photoRequest({ url: `/api/v1/photo/records/${id}`, method: 'DELETE', auth: true }),
  // 对象透传：{ original_key, spec_code, background_color, hd, beautify, cloth_code, custom_w, custom_h }
  generate: (data) =>
    photoRequest({
      url: '/api/v1/photo/generate',
      method: 'POST',
      data,
      auth: true,
      showLoading: true,
      loadingMsg: 'AI 制作中…',
    }),
  qualityCheck: (originalKey) =>
    photoRequest({ url: '/api/v1/photo/quality-check', method: 'POST', data: { original_key: originalKey }, auth: true }),
  compliance: (originalKey) =>
    photoRequest({ url: '/api/v1/photo/compliance', method: 'POST', data: { original_key: originalKey }, auth: true }),
  task: (id) => photoRequest({ url: `/api/v1/photo/tasks/${id}`, auth: true, showError: false }),
};

export const zjzTools = {
  recolor: ({ originalKey, background }) =>
    photoRequest({
      url: '/api/v1/tools/recolor',
      method: 'POST',
      data: { original_key: originalKey, background },
      auth: true,
      showLoading: true,
      loadingMsg: '处理中…',
    }),
  compressKb: ({ originalKey, targetKb }) =>
    photoRequest({
      url: '/api/v1/tools/compress-kb',
      method: 'POST',
      data: { original_key: originalKey, target_kb: targetKb },
      auth: true,
      showLoading: true,
      loadingMsg: '处理中…',
    }),
  resizePx: ({ originalKey, width, height, keepRatio }) =>
    photoRequest({
      url: '/api/v1/tools/resize-px',
      method: 'POST',
      data: { original_key: originalKey, width, height, keep_ratio: keepRatio },
      auth: true,
      showLoading: true,
      loadingMsg: '处理中…',
    }),
};

export async function refreshVipToStorage() {
  if (!getPhotoToken()) return null;
  try {
    const me = await zjzMember.me();
    const u = getPhotoUser() || {};
    const next = {
      ...u,
      isVip: !!me?.isVip,
      expire: me?.expire || '',
      planCode: me?.planCode || '',
    };
    setPhotoSession({ user: next });
    return next;
  } catch {
    return getPhotoUser();
  }
}

export default {
  auth: zjzAuth,
  spec: zjzSpec,
  member: zjzMember,
  order: zjzOrder,
  pay: zjzPay,
  content: zjzContent,
  photo: zjzPhoto,
  upload: zjzUpload,
  tools: zjzTools,
  refreshVipToStorage,
};
