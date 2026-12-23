import type React from 'react'
import { Button } from '@/components/ui/button'
import type { Chats, Follows, Job, Posts, Resource, Selection } from './api'
import { peopleTicks } from './Follows'
import { JobPanel } from './JobPanel'
import { groups, listKinds, lists } from './lists'
import { treemap } from './treemap'
import { ErrorNote, Header } from './ui'

type Block = {
  name: string
  size?: number // undefined while unknown
  more?: boolean // there is more to read
  ids?: string[] // ticked; undefined while unknown
  loading: boolean
}

// The list a run's step removes from.
const listOf = (kind: string) => (['unfollow', 'disconnect', 'mutualUnfollow', 'followers'].includes(kind) ? 'follows' : kind === 'archive' || kind === 'delete' ? 'posts' : kind)

export function Overview({ chats, follows, posts, selection, job, stop, dismiss, showSelected }: {
  chats: Resource<Chats>
  follows: Resource<Follows>
  posts: Resource<Posts>
  selection: Resource<Selection>
  job: Job
  stop: () => void
  dismiss: () => void
  showSelected: (page: string) => void
}) {
  const chatList = chats.data?.chats ?? []
  const people = peopleTicks(follows.data)
  const connections = (['notFollowingBack', 'notFollowedBack', 'mutual'] as const).reduce((n, list) => n + (follows.data?.[list]?.length ?? 0), 0)
  const postList = posts.data?.posts ?? []

  const chosenChats = chatList.filter((c) => c.selected)
  const chosenPosts = postList.filter((p) => p.selected)
  const chatIds = chats.data && chosenChats.map((c) => c.id)
  const peopleIds = follows.data && people.flatMap((t) => t.users.map((u) => u.id))
  const postIds = posts.data && chosenPosts.map((p) => p.id)

  const blocks: Record<string, Block> = {
    chats: { name: 'Chats', size: chats.data && chatList.length, ids: chatIds, loading: chats.loading },
    follows: { name: 'People', size: follows.data && connections, ids: peopleIds, loading: follows.loading },
    posts: { name: 'Posts', size: posts.data && postList.length, ids: postIds, loading: posts.loading },
    ...Object.fromEntries(
      listKinds.map((kind) => {
        const of = selection.data?.[kind]
        return [kind, { name: lists[kind].name, size: of?.read ?? undefined, more: of?.more, ids: of?.ids, loading: selection.loading }]
      }),
    ),
  }
  const keys: string[] = groups.flatMap(([, keys]) => [...keys])
  const known = keys.reduce((n, k) => n + (blocks[k].size ?? 0), 0)
  const partial = keys.some((k) => blocks[k].size === undefined || blocks[k].more)
  // Small and unread lists keep a block big enough to read and click, so those are not to scale.
  const weight = (k: string) => Math.max(blocks[k].size ?? 0, known * 0.035, 1)
  const bySize = [...keys].sort((a, b) => weight(b) - weight(a))
  const rects = treemap(bySize.map(weight), { x: 0, y: 0, w: 155, h: 100 })
  const place = Object.fromEntries(bySize.map((k, i) => [k, rects[i]]))

  const loading = chats.loading || follows.loading || posts.loading || selection.loading
  const active = job.state === 'running' || job.state === 'stopping'
  // The same failure, such as an expired session, is shown once.
  const failures = [chats, follows, posts, selection].filter((r, i, all) => r.error && all.findIndex((o) => o.error === r.error) === i)

  const status = active
    ? 'A run is in progress. The next one can start when it ends.'
    : loading
        ? 'Waiting for your lists…'
      : failures.length
        ? 'Some lists could not be read, so what is planned there is not shown.'
        : 'Open a block to choose what to remove.'

  return (
    <>
      <div className="flex flex-wrap items-start justify-between gap-3">
        <Header title={loading && !known ? 'Reading your account…' : `${partial ? 'At least ' : ''}${known.toLocaleString('en')} traces`}>
          Area shows how much is there; the smallest blocks are drawn larger. {status}
        </Header>
        <div className="row">
          <Button variant="outline" size="lg" disabled={chats.loading || follows.loading || posts.loading} onClick={() => void Promise.all([chats.load(true), follows.load(true), posts.load(true)])}>
            Refresh
          </Button>
        </div>
      </div>
      {job.state !== 'idle' && <JobPanel job={job} stop={stop} dismiss={dismiss} />}
      {failures.map((r) => (
        <ErrorNote key={r.error} message={r.error!} retry={r.retry} />
      ))}
      <ul className="map">
        {keys.map((key) => {
          const b = blocks[key]
          const r = place[key]
          const running = active && listOf(job.kind) === key
          return (
            <li
              key={key}
              data-list={key}
              className={running ? 'block running' : 'block'}
              style={{ order: bySize.indexOf(key), left: `${r.x / 1.55}%`, top: `${r.y}%`, width: `${r.w / 1.55}%`, height: `${r.h}%` }}
            >
              <a className="face" href={`#/${key}`} style={{ viewTransitionName: `list-${key}` }} onClick={b.ids?.length ? () => showSelected(key) : undefined}>
                <span className="name">{b.name}</span>
                <b>{b.size === undefined ? (b.loading ? '…' : '?') : `${b.size.toLocaleString('en')}${b.more ? '+' : ''}`}</b>
                <span className="state">
                  {running
                    ? `Removing, ${job.done} of ${job.total} done`
                    : [b.size === undefined && !b.loading && 'Not read yet. Open to read.', !!b.ids?.length && `${b.ids.length} planned`].filter(Boolean).join(' ')}
                </span>
              </a>
              {running && job.done > 0 && (
                <span key={job.done} aria-hidden="true">
                  {Array.from({ length: 14 }, (_, i) => (
                    <i key={i} className="bit" style={{ '--dx': `${Math.cos(i * 2.4) * (60 + i * 9)}px`, '--dy': `${Math.sin(i * 2.4) * (60 + i * 9)}px` } as React.CSSProperties} />
                  ))}
                </span>
              )}
            </li>
          )
        })}
      </ul>
    </>
  )
}
