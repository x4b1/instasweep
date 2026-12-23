import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { useEffect, useRef, useState } from 'react'
import { api, day, duration, photo, useResource, when, type Item, type Items as Data, type Job, yearsAgo } from './api'
import { JobPanel } from './JobPanel'
import { count, lists, type ListKind } from './lists'
import { ActionBar, AgeSelect, Confirm, ErrorNote, focusRun, Header, Loading, NoMatch, PageCheck, Pager, Preview, ShowSelect, sorted, SortSelect, TickedOnly, usePages, useSelection, type Sorts, Tick, type Opener } from './ui'

export type ItemView = { query: string; age: string; show: string; sort: string }
export const allItems: ItemView = { query: '', age: 'all', show: 'all', sort: '' }

const hide = (e: { currentTarget: HTMLImageElement }) => (e.currentTarget.hidden = true)
const dated = (item: Item) => day(item.takenAt) !== 'Unknown'

export const itemName = (i: Item, one: string) =>
  i.title || [i.subtitle || (i.picture ? (i.video ? 'Video' : 'Photo') : one), dated(i) ? day(i.takenAt) : ''].filter(Boolean).join(', ')

// describe tells apart items that share a name, such as two posts by one author.
export function describe(i: Item, one: string) {
  const name = itemName(i, one)
  return [name, i.title && i.subtitle, i.title && dated(i) ? day(i.takenAt) : ''].filter(Boolean).join(', ')
}

export function Items({ kind, onTicks, job, setJob, stop, dismiss, view, setView }: {
  kind: ListKind
  onTicks: (loaded: string[], ticked: string[]) => void
  job: Job
  setJob: (job: Job) => void
  stop: () => void
  dismiss: () => void
  view: ItemView
  setView: (view: ItemView) => void
}) {
  const list = lists[kind]
  const dialog = useRef<Opener>(null)
  // Mounted only while its page is open, so Instagram is not asked for every list at once.
  const items = useResource<Data>(`/api/items/${kind}`)
  const selection = useSelection(items, `/api/items/${kind}/select`, (d, ids, selected) => {
    const changed = new Set(ids)
    return { ...d, items: d.items.map((i) => (changed.has(i.id) ? { ...i, selected } : i)) }
  })

  const preview = useRef<Opener>(null)
  const [viewing, setViewing] = useState('')
  const [reading, setReading] = useState(false)
  const keep = useRef(false)
  // Leaving the page stops the reading.
  useEffect(() => () => void (keep.current = false), [])

  async function readMore(all: boolean) {
    keep.current = all
    setReading(true)
    selection.setError('')
    try {
      let next: Data
      do {
        next = await api<Data>(`/api/items/${kind}?more=1`)
        const got = next
        items.set(() => got)
      } while (keep.current && next.more)
    } catch (e) {
      selection.setError((e as Error).message)
    } finally {
      setReading(false)
    }
  }

  // Removed items leave the server's cache, so reload as a run advances.
  const inRun = job.kinds?.includes(kind)
  const { load } = items
  useEffect(() => {
    if (inRun) void load(false, true)
  }, [inRun, job.done, job.state, load])

  // Keeps the counts in the sidebar and Overview in step with the ticks here.
  useEffect(() => {
    if (items.data) onTicks(items.data.items.map((i) => i.id), items.data.items.filter((i) => i.selected).map((i) => i.id))
  }, [items.data])

  const all = items.data?.items ?? []
  const hasTitles = all.some((i) => i.title)
  const hasDates = all.some(dated)
  const before = view.age === 'all' ? undefined : yearsAgo(Number(view.age))
  const sorts: Sorts<Item> = {
    ...(hasDates && {
      newest: { label: 'Newest first', by: (a: Item, b: Item) => b.takenAt.localeCompare(a.takenAt) },
      oldest: { label: 'Oldest first', by: (a: Item, b: Item) => a.takenAt.localeCompare(b.takenAt) },
    }),
    ...(hasTitles && { name: { label: 'Name A to Z', by: (a: Item, b: Item) => a.title.localeCompare(b.title) } }),
  }
  const matching = all.filter(
    (i) =>
      `${i.title} ${i.subtitle}`.toLowerCase().includes(view.query.toLowerCase()) &&
      (!before || (dated(i) && new Date(i.takenAt) < before)) &&
      (view.show === 'all' || i.selected === (view.show === 'selected')),
  )
  const shown = sorted(matching, sorts, view.sort)
  const pages = usePages(shown, Object.values(view).join('\n'))
  const order = pages.items.map((i) => i.id)
  // Reaching the last page reads on. Not while filtering: few matches would read the whole list.
  const filtering = view.query !== '' || view.age !== 'all' || view.show !== 'all'
  const wantMore = !!items.data?.more && !filtering && pages.page === pages.count - 1
  useEffect(() => {
    if (wantMore && !reading && !selection.error) void readMore(false)
  }, [wantMore, reading, selection.error])
  const chosen = all.filter((i) => i.selected)
  const active = job.state === 'running' || job.state === 'stopping'
  const action = `${list.verb} ${count(kind, chosen.length)}`
  const name = (i: Item) => describe(i, list.one)
  const label = (i: Item) => i.title || (list.layout === 'grid' ? (i.video ? 'Video' : 'Photo') : i.subtitle || `Unnamed ${list.one}`)
  const hidden = chosen.filter((c) => !shown.some((s) => s.id === c.id)).length
  const open = (id: string) => {
    setViewing(id)
    preview.current?.showModal()
  }

  async function start() {
    selection.setError('')
    try {
      const next = await api<Job>('/api/job', 'POST', { tasks: [{ kind, ids: chosen.map((i) => i.id) }] })
      focusRun()
      setJob(next)
    } catch (e) {
      selection.setError((e as Error).message)
    }
  }

  const tick = (i: Item & { selected: boolean }) => (
    <Tick
                        checked={i.selected}
                        change={(checked, shift) => selection.toggle(order, i.id, checked, shift)}
      aria-label={`${list.verb} ${name(i)}`}
    />
  )
  const link = (i: Item, text: string) =>
    i.url ? (
      <a href={i.url} target="_blank" rel="noreferrer">{text}</a>
    ) : (
      <span>{text}</span>
    )

  return (
    <>
      <Header title={list.name} list={kind} resource={items}>{list.intro}</Header>
      {job.state !== 'idle' && <JobPanel job={job} stop={stop} dismiss={dismiss} />}
      {items.error && <ErrorNote message={items.error} retry={items.retry} />}
      {!items.data && items.loading && <Loading what={`your ${list.name.toLowerCase()}`} />}

      {items.data && all.length === 0 && (
        <p className="panel empty">
          Nothing in {list.name} when read at {when(items.data.readAt)}. Refresh to check again.
        </p>
      )}

      {all.length > 0 && (
        <section className="panel">
          <div className="toolbar">
            <Input
              type="search"
              aria-label={`Search ${list.name.toLowerCase()}`}
              placeholder="Search"
              value={view.query}
              onChange={(e) => setView({ ...view, query: e.target.value })}
            />
            {hasDates && <AgeSelect value={view.age} change={(age) => setView({ ...view, age })} />}
            <ShowSelect value={view.show} change={(show) => setView({ ...view, show })} />
            <SortSelect value={view.sort} change={(sort) => setView({ ...view, sort })} sorts={sorts} label="Instagram's order" />
          </div>
          {items.data?.more && (
            <div className="row more">
              <p className="muted" role="status">
                {all.length} read so far{reading ? ', reading…' : '. Search and filters only cover these.'}
              </p>
              {reading ? (
                <Button variant="outline" onClick={() => (keep.current = false)}>Stop reading</Button>
              ) : (
                <>
                  <Button variant="outline" onClick={() => void readMore(false)} disabled={items.loading}>Read more</Button>
                  <Button variant="outline" onClick={() => void readMore(true)} disabled={items.loading}>Read all</Button>
                </>
              )}
            </div>
          )}
          <TickedOnly show={view.show} clear={() => setView({ ...view, show: 'all' })} />
          <PageCheck items={pages.items} selection={selection} />
          {list.layout === 'grid' ? (
            <ul className="tiles">
              {pages.items.map((i) => (
                <li key={i.id} className={i.selected ? 'selected' : undefined}>
                  <div className="tile">
                    {/* The picture opens it, as everywhere; only the box ticks. */}
                    <button className="open" onClick={() => open(i.id)} aria-label={`View ${name(i)}`}>
                      {i.picture && <img src={photo(i.picture)} alt="" loading="lazy" onError={hide} />}
                      <span>View</span>
                    </button>
                    <label className="hit">{tick(i)}</label>
                  </div>
                  {link(i, label(i))}
                  {i.title && i.subtitle && <p className="muted">{i.subtitle}</p>}
                  <p className="muted">
                    {dated(i) && <span className="date">{day(i.takenAt)}</span>}
                    {i.video && i.title && ' · Video'}
                  </p>
                </li>
              ))}
            </ul>
          ) : (
            <ul className="users">
              {pages.items.map((i) => (
                <li key={i.id} className={i.selected ? 'selected' : undefined}>
                  <label className="hit">{tick(i)}</label>
                  <div>
                    {link(i, label(i))}
                    <p className="muted">
                      {[i.title ? i.subtitle : '', dated(i) ? `Last message ${day(i.takenAt)}` : ''].filter(Boolean).join(' · ')}
                    </p>
                  </div>
                </li>
              ))}
            </ul>
          )}
          <Pager pages={pages} />
          {!shown.length && <NoMatch what="Nothing matches this search and filter." clear={() => setView(allItems)} />}
          <ActionBar
            summary={`${chosen.length} ticked, ${shown.length} of ${all.length} matching`}
            hidden={hidden}
            showTicked={() => setView({ ...allItems, show: 'selected' })}
            selection={selection}
            items={shown}
            hint={active ? 'A run is in progress; unticking still protects what it has not reached' : chosen.length ? '' : `Tick to ${list.verb.toLowerCase()}`}
            action={chosen.length ? action : list.verb}
            disabled={active || !chosen.length || selection.saving || items.loading}
            confirm={() => dialog.current?.showModal()}
          />
        </section>
      )}

      <Preview dialog={preview} all={all} shown={shown} viewing={viewing} view={setViewing}>
        {(viewed) => (
          <>
            {viewed.full && <img src={photo(viewed.full)} alt={viewed.title || 'No caption'} />}
            <p>{viewed.title}</p>
            <p className="muted">
              {[viewed.subtitle, dated(viewed) ? day(viewed.takenAt) : '', viewed.video ? 'Video, showing its cover' : ''].filter(Boolean).join(' · ')}
            </p>
            {viewed.url && <p>{link(viewed, 'Open in Instagram')}</p>}
            <label className="hit">{tick(viewed)} Tick to {list.verb.toLowerCase()}</label>
          </>
        )}
      </Preview>

      <Confirm
        dialog={dialog}
        action={action}
        confirm={() => void start()}
        included={chosen.map((i) => ({ id: i.id, name: name(i), picture: i.picture }))}
        run
      >
        <p>
          Includes ticked ones on other pages or hidden by your search or filter. {list.consequence}
          {job.secondsPerUnfollow > 0 && ` It takes about ${duration(chosen.length * job.secondsPerUnfollow)}.`} You can stop
          it at any point. Removing a lot can get your account restricted.
        </p>
      </Confirm>
    </>
  )
}
