const SKIP_SMS_MOBILES = ['17376202088']

export function isSkipSmsMobile(v) {
  return SKIP_SMS_MOBILES.includes(String(v || '').trim())
}

function normalizeMobile(raw) {
  let s = String(raw || '').replace(/[^\d+]/g, '')
  if (s.startsWith('+86')) s = s.slice(3)
  if (s.startsWith('86') && s.length === 13) s = s.slice(2)
  if (/^1[3-9]\d{9}$/.test(s)) return s
  return ''
}

function readAndroidSim() {
  const main = plus.android.runtimeMainActivity()
  const Context = plus.android.importClass('android.content.Context')
  plus.android.importClass('android.telephony.TelephonyManager')
  const tm = main.getSystemService(Context.TELEPHONY_SERVICE)
  plus.android.importClass(tm)
  const found = []
  const push = (v) => {
    const n = normalizeMobile(v)
    if (n && !found.includes(n)) found.push(n)
  }
  try {
    push(tm.getLine1Number())
  } catch (e) { /* ignore */ }
  try {
    plus.android.importClass('android.telephony.SubscriptionManager')
    const sm = main.getSystemService('telephony_subscription_service')
    if (sm) {
      plus.android.importClass(sm)
      const list = sm.getActiveSubscriptionInfoList()
      if (list) {
        const size = list.size()
        for (let i = 0; i < size; i += 1) {
          const info = list.get(i)
          plus.android.importClass(info)
          push(info.getNumber())
        }
      }
    }
  } catch (e) { /* ignore */ }
  return found[0] || ''
}

export function getSimMobile() {
  return new Promise((resolve) => {
    let platform = ''
    try {
      platform = uni.getSystemInfoSync().platform || ''
    } catch (e) {
      resolve('')
      return
    }
    if (platform !== 'android' || typeof plus === 'undefined' || !plus.android) {
      resolve('')
      return
    }
    const finish = () => {
      try {
        resolve(readAndroidSim())
      } catch (e) {
        resolve('')
      }
    }
    const perms = [
      'android.permission.READ_PHONE_STATE',
      'android.permission.READ_PHONE_NUMBERS',
    ]
    try {
      plus.android.requestPermissions(
        perms,
        () => finish(),
        () => finish(),
      )
    } catch (e) {
      finish()
    }
  })
}
