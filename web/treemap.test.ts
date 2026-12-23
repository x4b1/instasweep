// Run: node --test treemap.test.ts
import assert from 'node:assert/strict'
import { test } from 'node:test'
import { treemap } from './src/treemap.ts'

test('areas follow weights and fill the box without overlap', () => {
  const weights = [4210, 1840, 642, 388, 312, 231, 200, 200, 200]
  const box = { x: 0, y: 0, w: 155, h: 100 }
  const rects = treemap(weights, box)
  const total = weights.reduce((a, b) => a + b, 0)
  rects.forEach((r, i) => assert.ok(Math.abs(r.w * r.h - (15500 * weights[i]) / total) < 1e-6))
  for (const [i, a] of rects.entries()) {
    assert.ok(a.x >= 0 && a.y >= 0 && a.x + a.w <= box.w + 1e-9 && a.y + a.h <= box.h + 1e-9)
    for (const b of rects.slice(i + 1)) {
      const over = Math.min(a.x + a.w, b.x + b.w) - Math.max(a.x, b.x) > 1e-9 && Math.min(a.y + a.h, b.y + b.h) - Math.max(a.y, b.y) > 1e-9
      assert.ok(!over)
    }
  }
})

test('one and none', () => {
  assert.deepEqual(treemap([], { x: 0, y: 0, w: 1, h: 1 }), [])
  assert.deepEqual(treemap([5], { x: 0, y: 0, w: 1, h: 1 }), [{ x: 0, y: 0, w: 1, h: 1 }])
})
