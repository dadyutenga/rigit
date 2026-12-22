import assert from 'node:assert/strict'
import test from 'node:test'
import { classifyFlushStatus, isNetworkFailure, shouldQueueMutation } from './sync.ts'
import { todayISO } from './dates.ts'

test('queues only network failures for mutations', () => {
  assert.equal(shouldQueueMutation('PATCH', new TypeError('Failed to fetch'), true), true)
  assert.equal(shouldQueueMutation('PUT', new Error('nope'), false), true)
  assert.equal(shouldQueueMutation('POST', new Error('validation'), true), false)
  assert.equal(shouldQueueMutation('GET', new TypeError('Failed to fetch'), true), false)
  assert.equal(isNetworkFailure(new Error('boom'), true), false)
})

test('classifies flush outcomes', () => {
  assert.equal(classifyFlushStatus(200), 'done')
  assert.equal(classifyFlushStatus(412), 'failed')
  assert.equal(classifyFlushStatus(500), 'retry')
  assert.equal(classifyFlushStatus(429), 'retry')
})

test('todayISO uses the local calendar date', () => {
  const now = new Date()
  const expected = `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}-${String(now.getDate()).padStart(2, '0')}`
  assert.equal(todayISO(), expected)
})
