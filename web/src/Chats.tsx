import { Input } from '@/components/ui/input'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { useRef } from 'react'
import { api, day, duration, plural, type Chats as Data, type Job, type Resource, yearsAgo } from './api'
import { JobPanel } from './JobPanel'
import { ActionBar, Confirm, ErrorNote, focusRun, Header, Loading, NoMatch, Pager, sorted, SortSelect, TickedOnly, usePages, useSelection, AgeSelect, ShowSelect, type Sorts, Tick, type Opener } from './ui'

export type ChatView = { query: string; type: string; age: string; show: string; sort: string }
export const allChats: ChatView = { query: '', type: 'all', age: 'all', show: 'all', sort: '' }

type Chat = NonNullable<Data['chats']>[number]
const sorts: Sorts<Chat> = {
  newest: { label: 'Newest first', by: (a, b) => b.lastActivity.localeCompare(a.lastActivity) },
  name: { label: 'Name A to Z', by: (a, b) => a.name.localeCompare(b.name) },
}

export function Chats({ chats, job, setJob, stop, dismiss, view, setView }: {
  chats: Resource<Data>
  job: Job
  setJob: (job: Job) => void
  stop: () => void
  dismiss: () => void
  view: ChatView
  setView: (view: ChatView) => void
}) {
  const dialog = useRef<Opener>(null)
  const selection = useSelection(chats, '/api/chats/select', (d, ids, selected) => {
    const changed = new Set(ids)
    return { ...d, chats: (d.chats ?? []).map((c) => (changed.has(c.id) ? { ...c, selected } : c)) }
  })

  const all = chats.data?.chats ?? []
  const before = view.age === 'all' ? undefined : yearsAgo(Number(view.age))
  const matching = all.filter(
    (c) =>
      c.name.toLowerCase().includes(view.query.toLowerCase()) &&
      (view.type === 'all' || c.request === (view.type === 'request')) &&
      (!before || (day(c.lastActivity) !== 'Unknown' && new Date(c.lastActivity) < before)) &&
      (view.show === 'all' || c.selected === (view.show === 'selected')),
  )
  const shown = sorted(matching, sorts, view.sort)
  const pages = usePages(shown, Object.values(view).join('\n'))
  const order = pages.items.map((c) => c.id)
  const chosen = all.filter((c) => c.selected)
  const requests = chosen.filter((c) => c.request).length
  const others = chosen.length - requests
  const hidden = chosen.filter((c) => !shown.some((s) => s.id === c.id)).length
  const active = job.state === 'running' || job.state === 'stopping'
  const action = `Delete ${plural(chosen.length, 'chat')}`

  async function start() {
    selection.setError('')
    try {
      const next = await api<Job>('/api/job', 'POST', { tasks: [{ kind: 'chats', ids: chosen.map((c) => c.id) }] })
      focusRun()
      setJob(next)
    } catch (e) {
      selection.setError((e as Error).message)
    }
  }

  return (
    <>
      <Header title="Chats" list="chats" resource={chats}>
        Tick what to delete. Only your copy is removed. Requests come first, then the oldest.
      </Header>
      {job.state !== 'idle' && <JobPanel job={job} stop={stop} dismiss={dismiss} />}
      {chats.error && <ErrorNote message={chats.error} retry={chats.retry} />}
      {!chats.data && chats.loading && <Loading what="your chats" />}

      {chats.data && all.length === 0 && (
        <p className="panel empty">Nothing to delete: no message requests and no one-to-one chats.</p>
      )}

      {all.length > 0 && (
        <section className="panel">
          <div className="toolbar">
            <Input
              type="search"
              aria-label="Search chats"
              placeholder="Search chats"
              value={view.query}
              onChange={(e) => setView({ ...view, query: e.target.value })}
            />
            <NativeSelect aria-label="Type" value={view.type} onChange={(e) => setView({ ...view, type: e.target.value })}>
              <NativeSelectOption value="all">All types</NativeSelectOption>
              <NativeSelectOption value="request">Requests</NativeSelectOption>
              <NativeSelectOption value="chat">Chats</NativeSelectOption>
            </NativeSelect>
            <AgeSelect label="Last message" value={view.age} change={(age) => setView({ ...view, age })} />
            <ShowSelect value={view.show} change={(show) => setView({ ...view, show })} />
            <SortSelect value={view.sort} change={(sort) => setView({ ...view, sort })} sorts={sorts} label="Requests, then oldest" />
          </div>
          <TickedOnly show={view.show} clear={() => setView({ ...view, show: 'all' })} />
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>
                  <label className="hit">
                    <Tick
                      aria-label="All on this page"
                      checked={pages.items.length > 0 && pages.items.every((c) => c.selected)}
                      disabled={!shown.length}
                      change={(checked) => selection.bulk(pages.items, checked)}
                    />
                    <span className="wide">All</span>
                  </label>
                </TableHead>
                <TableHead>Name</TableHead>
                <TableHead>Type</TableHead>
                <TableHead>Last message</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {pages.items.map((c) => (
                <TableRow key={c.id} className={c.selected ? 'selected' : undefined}>
                  <TableCell>
                    <label className="hit">
                      <Tick
                        checked={c.selected}
                        change={(checked, shift) => selection.toggle(order, c.id, checked, shift)}
                        aria-label={`Delete ${c.name || 'unnamed chat'}`}
                      />
                    </label>
                  </TableCell>
                  <TableCell>
                    {c.username ? (
                      <a href={`https://www.instagram.com/${encodeURIComponent(c.username)}`} target="_blank" rel="noreferrer">
                        {c.name || c.username}
                      </a>
                    ) : (
                      c.name || 'Unnamed chat'
                    )}
                  </TableCell>
                  <TableCell>{c.request ? 'Request' : 'Chat'}</TableCell>
                  <TableCell>{day(c.lastActivity)}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
          <Pager pages={pages} />
          {!shown.length && <NoMatch what="No chats match this search and filter." clear={() => setView(allChats)} />}
          <ActionBar
            summary={`${chosen.length} ticked, ${shown.length} of ${all.length} matching`}
            hidden={hidden}
            showTicked={() => setView({ ...allChats, show: 'selected' })}
            selection={selection}
            items={shown}
            hint={active ? 'A run is in progress; unticking still protects what it has not reached' : chosen.length ? '' : 'Tick chats to delete them'}
            action={chosen.length ? action : 'Delete'}
            disabled={active || !chosen.length || selection.saving}
            confirm={() => dialog.current?.showModal()}
          />
        </section>
      )}

      <Confirm
        dialog={dialog}
        action={action}
        confirm={() => void start()}
        included={chosen.map((c) => ({
          id: c.id,
          name: `${c.name || 'Unnamed chat'}, ${c.request ? 'request' : 'chat'}, last message ${day(c.lastActivity)}`,
        }))}
        run
      >
        <p>
          {[requests && plural(requests, 'request'), others && plural(others, 'chat')].filter(Boolean).join(' and ')}. The other{' '}
          {all.length - chosen.length} stay.
        </p>
        <p>
          Includes ticked chats on other pages or hidden by your search or filter. Only your copy is removed, and it cannot be undone.
          {job.secondsPerChat > 0 && ` It takes about ${duration(chosen.length * job.secondsPerChat)}.`} You can stop it
          at any point. Removing a lot can get your account restricted.
        </p>
      </Confirm>
    </>
  )
}
