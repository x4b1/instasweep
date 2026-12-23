import type { Follows } from './api'

export type Relation = 'notFollowingBack' | 'notFollowedBack' | 'mutual'
export type Action = '' | 'unfollow' | 'followers' | 'both' | 'keep'

// planned reads each account's action out of the saved sets. A choice made before
// the relationship changed may not apply any more: it will not run, so it is stale.
export function planned(data: Follows) {
  const relation = new Map<string, Relation>()
  for (const r of ['notFollowingBack', 'notFollowedBack', 'mutual'] as const) data[r]?.forEach((u) => relation.set(u.id, r))

  const plan = new Map<string, Action>()
  const stale = new Set<string>()
  const mark = (ids: string[] | null, action: Action, ...applies: Relation[]) =>
    ids?.forEach((id) => {
      const r = relation.get(id)
      // Gone from both lists: nothing to show.
      if (!r) return
      if (!applies.includes(r)) stale.add(id)
      // Ticked for both removals one by one is the same as for both.
      else plan.set(id, action === 'followers' && plan.has(id) ? 'both' : action)
    })
  mark(data.selected, 'unfollow', 'notFollowingBack')
  mark(data.selectedMutualUnfollow, 'unfollow', 'mutual')
  mark(data.selectedFollowers, 'followers', 'notFollowedBack', 'mutual')
  mark(data.selectedMutual, 'both', 'mutual')
  mark(data.keep, 'keep', 'notFollowingBack', 'notFollowedBack', 'mutual')
  for (const id of plan.keys()) stale.delete(id)
  return { plan, stale }
}
