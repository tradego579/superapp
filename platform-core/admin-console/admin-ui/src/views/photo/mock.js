/** @deprecated 证件照后台已对接真实 API，仅保留兼容导出 */
export {
  vipStatusMap,
  planTypeMap,
  taskStatusMap,
  orderStatusMap,
} from '@/api/photo'

export function useMock() {
  console.warn('[photo/mock] useMock 已废弃，请改用 @/api/photo')
  return {
    list: () => [],
    saveAll: () => {},
    nextId: () => 1,
    raw: {},
  }
}
