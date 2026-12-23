import { useEffect, useRef, useState, type KeyboardEvent } from 'react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { api, duration, photo, plural, type Follows as Data, type Job, type Kind, type Resource, type User } from './api'
import { JobPanel } from './JobPanel'
import { planned, type Action, type Relation } from './plan'
import { Confirm, ErrorNote, focusRun, Header, Included, Loading, NoMatch, RunAdvice, Tick, type Opener } from './ui'

export type FollowView = { relation: 'all' | Relation; status: '' | 'review' | 'planned' | 'kept'; query: string; sort: '' | 'name' }
export const allPeople: FollowView = { relation: 'all', status: '', query: '', sort: '' }

const relations: Record<Relation, string> = {
  notFollowingBack: 'Not following you back',
  notFollowedBack: 'You don’t follow back',
  mutual: 'Mutual',
}
const actions: Record<Action, string> = { '': 'No action', unfollow: 'Unfollow', followers: 'Remove follower', both: 'Both', keep: 'Keep' }
const allowed: Record<Relation, Action[]> = {
  notFollowingBack: ['', 'unfollow', 'keep'],
  notFollowedBack: ['', 'followers', 'keep'],
  mutual: ['', 'unfollow', 'followers', 'both', 'keep'],
}
const keys: Record<string, Action> = { u: 'unfollow', r: 'followers', b: 'both', p: 'keep', '0': '' }

// peopleTicks is every step a run takes over accounts, in the order they run.
export function peopleTicks(data?: Data) {
  const pick = (users: User[], ids: string[] | null | undefined) => {
    const ticked = new Set(ids)
    return users.filter((u) => ticked.has(u.id))
  }
  const followers = [...(data?.notFollowedBack ?? []), ...(data?.mutual ?? [])]
  return [
    { kind: 'unfollow', users: pick(data?.notFollowingBack ?? [], data?.selected) },
    { kind: 'disconnect', users: pick(data?.mutual ?? [], data?.selectedMutual) },
    { kind: 'mutualUnfollow', users: pick(data?.mutual ?? [], data?.selectedMutualUnfollow) },
    { kind: 'followers', users: pick(followers, data?.selectedFollowers) },
  ] satisfies { kind: Kind; users: User[] }[]
}

export const stepText = (kind: 'unfollow' | 'disconnect' | 'mutualUnfollow' | 'followers', n: number) =>
  ({
    unfollow: `Unfollow ${plural(n, 'account')}. Following a private account again needs their approval.`,
    disconnect: `Unfollow and remove as followers ${plural(n, 'mutual follow')}. Following a private account again needs their approval.`,
    mutualUnfollow: `Unfollow ${plural(n, 'mutual follow')}, who keep following you.`,
    followers: `Remove ${plural(n, 'follower')}. They can ask to follow you again, or just follow if your account is public.`,
  })[kind]

type Sets = 'selected' | 'selectedMutual' | 'selectedMutualUnfollow' | 'selectedFollowers' | 'keep'

// withPlan is what the server will hold once it has saved.
function withPlan(data: Data, ids: string[], action: Action): Data {
  const changed = new Set(ids)
  const mutual = new Set(data.mutual?.map((u) => u.id))
  const set = (key: Sets, wanted: (id: string) => boolean) => [...(data[key] ?? []).filter((id) => !changed.has(id)), ...ids.filter(wanted)]
  return {
    ...data,
    selected: set('selected', (id) => action === 'unfollow' && !mutual.has(id)),
    selectedMutualUnfollow: set('selectedMutualUnfollow', (id) => action === 'unfollow' && mutual.has(id)),
    selectedMutual: set('selectedMutual', () => action === 'both'),
    selectedFollowers: set('selectedFollowers', () => action === 'followers'),
    keep: set('keep', () => action === 'keep'),
  }
}

const batch = 100

export function Follows({ follows, job, setJob, stop, dismiss, view, setView }: {
  follows: Resource<Data>
  job: Job
  setJob: (job: Job) => void
  stop: () => void
  dismiss: () => void
  view: FollowView
  setView: (view: FollowView) => void
}) {
  const dialog = useRef<Opener>(null)
  const [error, setError] = useState('')
  const [picked, setPicked] = useState<ReadonlySet<string>>(new Set())
  const [undo, setUndo] = useState<Map<string, Action>>()
  const last = useRef('')

  const { plan, stale } = follows.data ? planned(follows.data) : { plan: new Map<string, Action>(), stale: new Set<string>() }
  const everyone = (Object.keys(relations) as Relation[]).flatMap((relation) =>
    (follows.data?.[relation] ?? []).map((u) => ({ ...u, relation, action: plan.get(u.id) ?? ('' as Action) })),
  )
  const query = view.query.toLowerCase()
  const shown = everyone
    .filter(
      (u) =>
        (view.relation === 'all' || u.relation === view.relation) &&
        `${u.username} ${u.fullname}`.toLowerCase().includes(query) &&
        // Kept accounts are out of the way unless asked for.
        (view.status === 'kept' ? u.action === 'keep' : u.action !== 'keep') &&
        (view.status !== 'review' || !u.action) &&
        (view.status !== 'planned' || !!u.action),
    )
    .sort((a, b) => (view.sort === 'name' ? a.fullname.localeCompare(b.fullname) : a.username.localeCompare(b.username)))

  // Rows are added as the end of the table comes into view.
  const filters = Object.values(view).join('\n')
  const [more, setMore] = useState({ filters, limit: batch })
  const limit = more.filters === filters ? more.limit : batch
  const end = useRef<HTMLDivElement>(null)
  useEffect(() => {
    if (!end.current) return
    const observer = new IntersectionObserver(([entry]) => entry.isIntersecting && setMore({ filters, limit: limit + batch }), { rootMargin: '600px' })
    observer.observe(end.current)
    return () => observer.disconnect()
  }, [filters, limit, shown.length > limit])

  // Only what is on screen and matches counts as picked: no hidden surprises.
  const chosen = shown.filter((u) => picked.has(u.id))
  const steps = peopleTicks(follows.data).filter((s) => s.users.length)
  const total = steps.reduce((n, s) => n + s.users.length, 0)
  const seconds = steps.reduce((n, s) => n + s.users.length * job.secondsPerUnfollow * (s.kind === 'disconnect' ? 2 : 1), 0)
  const active = job.state === 'running' || job.state === 'stopping'

  async function save(changes: [Action, string[]][]) {
    setError('')
    for (const [action, ids] of changes) follows.set((d) => withPlan(d, ids, action))
    try {
      for (const [action, ids] of changes) await api('/api/follows/plan', 'POST', { ids, action })
    } catch (e) {
      setError(`Your choice was not saved. ${(e as Error).message}`)
      await follows.load(false, true)
    }
  }

  function decide(users: typeof everyone, action: Action) {
    const fit = users.filter((u) => allowed[u.relation].includes(action) && u.action !== action)
    if (!fit.length) return
    setUndo(new Map(fit.map((u) => [u.id, u.action])))
    void save([[action, fit.map((u) => u.id)]])
  }

  function revert() {
    const before = new Map<Action, string[]>()
    undo?.forEach((action, id) => before.set(action, [...(before.get(action) ?? []), id]))
    setUndo(undefined)
    void save([...before])
  }

  function pick(ids: string[], on: boolean) {
    setPicked((old) => {
      const next = new Set(old)
      for (const id of ids) if (on) next.add(id)
      else next.delete(id)
      return next
    })
  }

  // Shift picks everything from the previous tick.
  function toggle(id: string, on: boolean, shift: boolean) {
    const order = shown.map((u) => u.id)
    const from = order.indexOf(last.current)
    last.current = id
    pick(shift && from >= 0 ? order.slice(Math.min(from, order.indexOf(id)), Math.max(from, order.indexOf(id)) + 1) : [id], on)
  }

  async function start() {
    setError('')
    try {
      const next = await api<Job>('/api/job', 'POST', { tasks: steps.map((s) => ({ kind: s.kind, ids: s.users.map((u) => u.id) })) })
      focusRun()
      setJob(next)
    } catch (e) {
      setError((e as Error).message)
    }
  }

  const decideRow = (e: KeyboardEvent, user: (typeof everyone)[number]) => {
    const action = keys[e.key]
    if (action === undefined || e.metaKey || e.ctrlKey || e.altKey || (e.target as Element).closest('select')) return
    e.preventDefault()
    // A row about to leave the list hands the focus on, so the keyboard keeps its place.
    if ((action === 'keep' && view.status !== 'kept') || (action && view.status === 'review')) {
      const ticks = [...document.querySelectorAll<HTMLElement>('[data-tick]')]
      const at = ticks.indexOf(e.currentTarget.querySelector<HTMLElement>('[data-tick]')!)
      ;(ticks[at + 1] ?? ticks[at - 1])?.focus()
    }
    decide([user], action)
  }

  const outdated = everyone.filter((u) => stale.has(u.id))
  // One tab stop for the whole table: the row last used, else the first.
  const [current, setCurrent] = useState('')
  const stop_ = shown.slice(0, limit).some((u) => u.id === current) ? current : shown[0]?.id
  const count = (relation: Relation) => follows.data?.[relation]?.length ?? 0

  return (
    <>
      <Header title="People" list="follows" slim resource={follows} />
      {job.state !== 'idle' && <JobPanel job={job} stop={stop} dismiss={dismiss} />}
      {follows.error && <ErrorNote message={follows.error} retry={follows.retry} />}
      {!follows.data && follows.loading && <Loading what="followers and following" />}
      {follows.data && (
        <section className="people">
          <div className="toolbar">
            <Input type="search" aria-label="Search accounts" placeholder="Search accounts" value={view.query} onChange={(e) => setView({ ...view, query: e.target.value })} />
            <NativeSelect aria-label="Relationship" value={view.relation} onChange={(e) => setView({ ...view, relation: e.target.value as FollowView['relation'] })}>
              <NativeSelectOption value="all">Everyone ({everyone.length})</NativeSelectOption>
              {(Object.keys(relations) as Relation[]).map((r) => (
                <NativeSelectOption key={r} value={r}>{`${relations[r]} (${count(r)})`}</NativeSelectOption>
              ))}
            </NativeSelect>
            <NativeSelect aria-label="Decision" value={view.status} onChange={(e) => setView({ ...view, status: e.target.value as FollowView['status'] })}>
              <NativeSelectOption value="">All but kept</NativeSelectOption>
              <NativeSelectOption value="review">Not decided ({everyone.filter((u) => !u.action).length})</NativeSelectOption>
              <NativeSelectOption value="planned">Planned</NativeSelectOption>
              <NativeSelectOption value="kept">Kept ({follows.data.keep?.length ?? 0})</NativeSelectOption>
            </NativeSelect>
            <NativeSelect aria-label="Sort" value={view.sort} onChange={(e) => setView({ ...view, sort: e.target.value as FollowView['sort'] })}>
              <NativeSelectOption value="">By username</NativeSelectOption>
              <NativeSelectOption value="name">By name</NativeSelectOption>
            </NativeSelect>
          </div>

          {outdated.length > 0 && (
            <div role="status" className="row text-destructive">
              <p>
                {plural(outdated.length, 'choice')} will not run because the relationship changed:{' '}
                {outdated.slice(0, 5).map((u) => u.username).join(', ')}
                {outdated.length > 5 && ` and ${outdated.length - 5} more`}.
              </p>
              <Button variant="outline" onClick={() => void save([['', outdated.map((u) => u.id)]])}>Dismiss</Button>
            </div>
          )}

          <table>
            <TableHeader>
              <TableRow>
                <TableHead className="w-11">
                  <label className="hit">
                    <Tick
                      aria-label={`Select all ${shown.length} shown`}
                      checked={shown.length > 0 && chosen.length === shown.length}
                      disabled={!shown.length}
                      change={(on) => pick(shown.map((u) => u.id), on)}
                    />
                  </label>
                </TableHead>
                <TableHead>{plural(shown.length, 'account')}</TableHead>
                <TableHead className="wide">Relationship</TableHead>
                <TableHead>Action</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {shown.slice(0, limit).map((u) => (
                <TableRow key={u.id} className={u.action && u.action !== 'keep' ? 'planned' : undefined} onFocus={() => setCurrent(u.id)} onKeyDown={(e) => decideRow(e, u)}>
                  <TableCell>
                    {/* Shift-click picks a range; it must not also highlight the text. */}
                    <label className="hit" onMouseDown={(e) => e.shiftKey && e.preventDefault()}>
                      <Tick tabIndex={u.id === stop_ ? 0 : -1} aria-label={`Select ${u.username}`} checked={picked.has(u.id)} change={(on, shift) => toggle(u.id, on, shift)} />
                    </label>
                  </TableCell>
                  <TableCell>
                    <div className="flex items-center gap-2.5">
                      <span className="avatar">
                        <img src={photo(u.picture)} alt="" width="40" height="40" loading="lazy" onError={(e) => (e.currentTarget.hidden = true)} />
                      </span>
                      <div className="min-w-0">
                        <a href={`https://www.instagram.com/${encodeURIComponent(u.username)}`} target="_blank" rel="noreferrer" tabIndex={u.id === stop_ ? 0 : -1}>{u.username}</a>
                        <p className="muted">{u.fullname}</p>
                        <p className="muted narrow text-xs">{relations[u.relation]}</p>
                      </div>
                    </div>
                  </TableCell>
                  <TableCell className="wide muted">{relations[u.relation]}</TableCell>
                  <TableCell>
                    <NativeSelect className="w-40 max-[720px]:w-28" tabIndex={u.id === stop_ ? 0 : -1} aria-label={`Action for ${u.username}`} value={u.action} onChange={(e) => decide([u], e.target.value as Action)}>
                      {allowed[u.relation].map((a) => (
                        <NativeSelectOption key={a} value={a}>{actions[a]}</NativeSelectOption>
                      ))}
                    </NativeSelect>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </table>
          {shown.length > limit && <div ref={end} className="empty">Showing {limit} of {shown.length}…</div>}
          {!shown.length && <NoMatch what={everyone.length ? 'No one matches these filters.' : 'No one in either list.'} clear={() => setView(allPeople)} />}

          <div className="actionbar">
            {error && <ErrorNote message={error} />}
            {chosen.length > 0 && (
              <div className="row" role="group" aria-label="Set the selected accounts">
                <strong>{chosen.length} selected</strong>
                {(['unfollow', 'followers', 'both', 'keep', ''] as Action[]).map((a) => {
                  const fit = chosen.filter((u) => allowed[u.relation].includes(a)).length
                  return (
                    <Button key={a} variant="outline" size="lg" disabled={!fit} onClick={() => {
                      decide(chosen, a)
                      setPicked(new Set())
                    }}>
                      {a ? actions[a] : 'Clear action'}
                      {fit > 0 && fit < chosen.length && ` (${fit})`}
                    </Button>
                  )
                })}
                <Button variant="ghost" size="lg" onClick={() => setPicked(new Set())}>Deselect</Button>
              </div>
            )}
            <div className="row">
              <p className="muted" aria-live="polite">
                {active ? 'A run is in progress.' : total ? `${total} ${total === 1 ? 'person' : 'people'} planned` : 'Choose an action on a row, or select several.'}
              </p>
              {undo && <Button variant="ghost" size="lg" onClick={revert}>Undo last change ({undo.size})</Button>}
              <Button size="lg" className="danger ml-auto" disabled={active || !total || follows.loading} onClick={() => dialog.current?.showModal()}>
                {total ? `Apply to ${total} ${total === 1 ? 'person' : 'people'}` : 'Apply'}
              </Button>
            </div>
            <p className="keys muted text-xs">j / k move · space select · on the focused row: u unfollow · r remove follower · b both · p keep · 0 clear</p>
          </div>
        </section>
      )}

      <Confirm dialog={dialog} action={`Run ${plural(total, 'removal')}`} confirm={() => void start()}>
        <ol className="list-decimal pl-5">
          {steps.map((s) => (
            <li key={s.kind}>
              {stepText(s.kind, s.users.length)}
              <Included items={s.users.map((u) => ({ id: u.id, name: [u.username, u.fullname].filter(Boolean).join(', '), picture: u.picture }))} />
            </li>
          ))}
        </ol>
        <p>
          {seconds > 0 && `It takes about ${duration(seconds)}. `}You can stop it at any point. Removing many accounts can get
          yours restricted.
        </p>
        <RunAdvice count={total} />
      </Confirm>
    </>
  )
}
