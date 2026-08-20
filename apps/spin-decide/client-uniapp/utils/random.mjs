export function validRange(min, max) {
  return Number.isFinite(Number(min)) && Number.isFinite(Number(max)) && Number(min) < Number(max)
}

export function prependRecent(list, value, limit = 8) {
  return [value, ...list].slice(0, limit)
}
