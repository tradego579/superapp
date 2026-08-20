import test from 'node:test'
import assert from 'node:assert/strict'
import { gestureDirection, pointerX, ritualForIndex, normalizeRituals } from './ritual.js'

test('normalizes API incense types into the three reference rituals', () => {
  const result = normalizeRituals([
    { id: 'a', name: '平安香', blessing: '平安顺遂' },
    { id: 'b', name: '祈愿烛', blessing: '所愿皆成' },
  ])

  assert.equal(result.length, 3)
  assert.deepEqual(result.map((item) => item.count), [1, 2, 3])
  assert.equal(result[0].title, '逢考必过')
  assert.equal(result[1].kind, 'candle')
  assert.equal(result[2].title, '一生被爱')
})

test('wraps ritual selection in both directions', () => {
  const rituals = normalizeRituals([])
  assert.equal(ritualForIndex(rituals, -1).title, '一生被爱')
  assert.equal(ritualForIndex(rituals, 3).title, '逢考必过')
})

test('reads touch and mouse coordinates consistently', () => {
  assert.equal(pointerX({ changedTouches: [{ clientX: 120 }] }), 120)
  assert.equal(pointerX({ clientX: 260 }), 260)
})

test('recognizes horizontal swipe direction and ignores short drags', () => {
  assert.equal(gestureDirection(300, 210), 1)
  assert.equal(gestureDirection(100, 190), -1)
  assert.equal(gestureDirection(100, 130), 0)
})
