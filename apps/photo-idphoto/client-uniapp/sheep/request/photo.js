/**
 * 证件照 C 端请求：对接 photo-api（{ code, msg, data }）
 */
import { baseUrl } from '@superapp/uniapp-core/config';

const PHOTO_API_BASE =
  import.meta.env.SHOPRO_PHOTO_API_BASE ||
  (process.env.NODE_ENV === 'development' ? 'http://127.0.0.1:8000' : baseUrl);

const TOKEN_KEY = 'zjz_token';
const USER_KEY = 'zjz_user';

export function getPhotoToken() {
  return uni.getStorageSync(TOKEN_KEY) || '';
}

export function setPhotoSession({ token, user } = {}) {
  if (token) uni.setStorageSync(TOKEN_KEY, token);
  if (user) uni.setStorageSync(USER_KEY, user);
}

export function clearPhotoSession() {
  uni.removeStorageSync(TOKEN_KEY);
  uni.removeStorageSync(USER_KEY);
}

export function getPhotoUser() {
  return uni.getStorageSync(USER_KEY) || null;
}

/**
 * @param {object} opts
 * @param {string} opts.url  相对路径，如 /api/v1/specs
 * @param {string} [opts.method]
 * @param {object} [opts.data]
 * @param {boolean} [opts.auth] 需要登录
 * @param {boolean} [opts.showError]
 * @param {boolean} [opts.showLoading]
 */
export function photoRequest(opts = {}) {
  const {
    url,
    method = 'GET',
    data,
    auth = false,
    showError = true,
    showLoading = false,
    loadingMsg = '加载中',
  } = opts;

  if (auth && !getPhotoToken()) {
    uni.navigateTo({ url: '/pages/zjz/auth/login' });
    return Promise.reject(new Error('未登录'));
  }

  if (showLoading) {
    uni.showLoading({ title: loadingMsg, mask: true });
  }

  const header = {
    Accept: 'application/json',
    'Content-Type': 'application/json',
    platform: 'uniapp',
  };
  const token = getPhotoToken();
  if (token) header.Authorization = `Bearer ${token}`;

  return new Promise((resolve, reject) => {
    uni.request({
      url: PHOTO_API_BASE.replace(/\/$/, '') + url,
      method,
      data,
      header,
      timeout: 15000,
      success: (res) => {
        showLoading && uni.hideLoading();
        const body = res.data || {};
        if (res.statusCode === 401 || body.code === 401) {
          clearPhotoSession();
          if (showError) uni.showToast({ title: '请重新登录', icon: 'none' });
          reject(body);
          return;
        }
        if (body.code !== 0 && body.code !== undefined) {
          if (showError) {
            uni.showToast({ title: body.msg || body.message || '请求失败', icon: 'none' });
          }
          reject(body);
          return;
        }
        resolve(body.data !== undefined ? body.data : body);
      },
      fail: (err) => {
        showLoading && uni.hideLoading();
        if (showError) uni.showToast({ title: '网络异常，请检查 photo-api', icon: 'none' });
        reject(err);
      },
    });
  });
}

export const photoApiBase = PHOTO_API_BASE;

/**
 * 把 /uploads/xxx 相对路径拼成完整 URL（已是 http 开头则原样返回）
 */
export function photoFullUrl(u) {
  if (!u) return '';
  if (/^https?:\/\//.test(u)) return u;
  return PHOTO_API_BASE.replace(/\/$/, '') + (u.startsWith('/') ? u : `/${u}`);
}

// H5 端 dataURL 转 File（uni.uploadFile 的 file 参数仅 H5 支持）
function dataUrlToFile(dataURL, filename = `photo_${Date.now()}.jpg`) {
  const [head, body] = dataURL.split(',');
  const mime = (head.match(/data:(.*?);base64/) || [])[1] || 'image/jpeg';
  const bin = atob(body || '');
  const arr = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) arr[i] = bin.charCodeAt(i);
  return new File([arr], filename, { type: mime });
}

/**
 * 上传图片到 photo-api，返回 { key, url }
 * @param {string} filePathOrDataURL App/小程序传 filePath；H5 也支持 data:image/...;base64,... 的 dataURL
 */
export function photoUpload(filePathOrDataURL) {
  const token = getPhotoToken();
  if (!token) {
    uni.navigateTo({ url: '/pages/zjz/auth/login' });
    return Promise.reject(new Error('未登录'));
  }

  const doUpload = (params) =>
    new Promise((resolve, reject) => {
      uni.uploadFile({
        url: PHOTO_API_BASE.replace(/\/$/, '') + '/api/v1/upload',
        name: 'file',
        header: { Authorization: `Bearer ${token}`, platform: 'uniapp' },
        ...params,
        success: (res) => {
          let body = {};
          try {
            body = typeof res.data === 'string' ? JSON.parse(res.data) : res.data || {};
          } catch (e) {
            /* 非 JSON 响应 */
          }
          if (res.statusCode === 401 || body.code === 401) {
            clearPhotoSession();
            uni.showToast({ title: '请重新登录', icon: 'none' });
            reject(body);
            return;
          }
          if (body.code !== 0 && body.code !== undefined) {
            uni.showToast({ title: body.msg || '上传失败', icon: 'none' });
            reject(body);
            return;
          }
          if (body.code === 0) {
            resolve(body.data || {});
            return;
          }
          uni.showToast({ title: '上传失败', icon: 'none' });
          reject(body);
        },
        fail: (err) => {
          uni.showToast({ title: '上传失败，请检查网络', icon: 'none' });
          reject(err);
        },
      });
    });

  // #ifdef H5
  if (typeof filePathOrDataURL === 'string' && filePathOrDataURL.startsWith('data:')) {
    try {
      return doUpload({ file: dataUrlToFile(filePathOrDataURL) });
    } catch (e) {
      return Promise.reject(e);
    }
  }
  // #endif
  return doUpload({ filePath: filePathOrDataURL });
}


/**
 * 保存结果图到相册：H5 走 a[download]，App/小程序先 downloadFile 再 saveImageToPhotosAlbum
 */
export function photoSaveToAlbum(url) {
  if (!url) return;
  // #ifdef H5
  const a = document.createElement('a');
  a.href = url;
  a.download = `zjz_${Date.now()}.jpg`;
  a.target = '_blank';
  document.body.appendChild(a);
  a.click();
  a.remove();
  uni.showToast({ title: '已开始下载', icon: 'none' });
  // #endif
  // #ifndef H5
  uni.showLoading({ title: '保存中…', mask: true });
  uni.downloadFile({
    url,
    success: (r) => {
      if (r.statusCode !== 200 || !r.tempFilePath) {
        uni.hideLoading();
        uni.showToast({ title: '下载失败', icon: 'none' });
        return;
      }
      uni.saveImageToPhotosAlbum({
        filePath: r.tempFilePath,
        success: () => uni.showToast({ title: '已保存到相册', icon: 'none' }),
        fail: () => uni.showToast({ title: '保存失败，请检查相册权限', icon: 'none' }),
        complete: () => uni.hideLoading(),
      });
    },
    fail: () => {
      uni.hideLoading();
      uni.showToast({ title: '下载失败', icon: 'none' });
    },
  });
  // #endif
}
