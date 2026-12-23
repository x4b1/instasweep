// Run: node --test plan.test.ts
import assert from 'node:assert/strict'
import { test } from 'node:test'
import { planned } from './src/plan.ts'

const users = (...ids: string[]) => ids.map((id) => ({ id, username: id, fullname: '', picture: '' }))

test('choices that stopped applying are stale, not planned', () => {
  const { plan, stale } = planned({
    notFollowingBack: users('a', 'b'),
    notFollowedBack: users('c'),
    mutual: users('d', 'e'),
    selected: ['a', 'd', 'gone'],
    selectedMutual: ['b'],
    selectedMutualUnfollow: ['e'],
    selectedFollowers: ['c', 'e'],
    keep: [],
    readAt: '',
  })
  assert.deepEqual(Object.fromEntries(plan), { a: 'unfollow', c: 'followers', e: 'both' })
  assert.deepEqual([...stale].sort(), ['b', 'd'])
})
