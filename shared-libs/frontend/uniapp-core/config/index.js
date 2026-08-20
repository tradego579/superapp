// 环境切换：.env.development / .env.production（说明见 ENV.md）
import packageInfo from '@/package.json';

const { version } = packageInfo;
export const appName = import.meta.env.SHOPRO_APP_NAME || packageInfo.displayName || '最美电子证件照';
export let baseUrl;
if (process.env.NODE_ENV === 'development') {
  // 开发态读 SHOPRO_DEV_BASE_URL（见 .env.development）
  baseUrl = import.meta.env.SHOPRO_DEV_BASE_URL;
} else {
  // 生产构建写入包内：http://114.215.180.117:19780（见 .env.production）
  baseUrl = import.meta.env.SHOPRO_BASE_URL;
}
if (typeof baseUrl === 'undefined') {
  console.error('请检查.env配置文件是否存在');
} else {
  console.log(`[${appName} ${version}]`);
}
export const apiPath = import.meta.env.SHOPRO_API_PATH;

export const staticUrl = import.meta.env.SHOPRO_STATIC_URL;

export default {
  appName,
  baseUrl,
  apiPath,
  staticUrl,
};
