import test from 'node:test'
import assert from 'node:assert/strict'
import { prependRecent, validRange } from './random.mjs'

test('accepts only ascending numeric ranges', () => {
  assert.equal(validRange(1, 100), true)
  assert.equal(validRange(10, 10), false)
  assert.equal(validRange(20, 10), false)
})

test('keeps the newest eight random results', () => {
  assert.deepEqual(prependRecent([2, 3, 4], 1, 3), [1, 2, 3])
})
