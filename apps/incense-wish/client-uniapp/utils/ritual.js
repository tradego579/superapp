const defaults = [
  { id: 'exam', name: '静心香', title: '逢考必过', subtitle: 'Pass Every Test', count: 1, kind: 'incense', blessing: '愿你沉着从容，所学皆有所用' },
  { id: 'fortune', name: '祈愿烛', title: '官运亨通', subtitle: 'Official Luck', count: 2, kind: 'candle', blessing: '愿你前路通达，所行皆有回响' },
  { id: 'love', name: '平安香', title: '一生被爱', subtitle: 'A Lifetime Of Being Loved', count: 3, kind: 'incense', blessing: '愿你被爱环绕，也有余力爱人' },
]

export function normalizeRituals(apiTypes = []) {
  return defaults.map((fallback, index) => {
    const source = apiTypes[index] || {}
    return {
      ...fallback,
      id: source.id || fallback.id,
      name: source.name || fallback.name,
      blessing: source.blessing || fallback.blessing,
    }
  })
}

export function ritualForIndex(rituals, index) {
  if (!rituals.length) return null
  const wrapped = ((index % rituals.length) + rituals.length) % rituals.length
  return rituals[wrapped]
}

export function pointerX(event) {
  return event?.changedTouches?.[0]?.clientX ?? event?.touches?.[0]?.clientX ?? event?.clientX ?? 0
}

export function gestureDirection(startX, endX, threshold = 52) {
  const delta = endX - startX
  if (Math.abs(delta) <= threshold) return 0
  return delta < 0 ? 1 : -1
}
