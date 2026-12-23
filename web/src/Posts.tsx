import { Input } from '@/components/ui/input'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { useRef, useState } from 'react'
import { api, day, duration, photo, plural, type Posts as Data, type Job, type Resource, yearsAgo } from './api'
import { JobPanel } from './JobPanel'
import { ActionBar, Confirm, ErrorNote, focusRun, Header, Loading, NoMatch, Pager, Preview, sorted, SortSelect, TickedOnly, usePages, useSelection, AgeSelect, ShowSelect, type Sorts, Tick, type Opener } from './ui'

export type PostView = { query: string; age: string; show: string; sort: string }
export const allPosts: PostView = { query: '', age: 'all', show: 'all', sort: '' }

type Post = NonNullable<Data['posts']>[number]
const sorts: Sorts<Post> = {
  oldest: { label: 'Oldest first', by: (a, b) => a.takenAt.localeCompare(b.takenAt) },
  likes: { label: 'Most likes', by: (a, b) => b.likes - a.likes },
  comments: { label: 'Most comments', by: (a, b) => b.comments - a.comments },
}

export function Posts({ posts, job, setJob, stop, dismiss, view, setView }: {
  posts: Resource<Data>
  job: Job
  setJob: (job: Job) => void
  stop: () => void
  dismiss: () => void
  view: PostView
  setView: (view: PostView) => void
}) {
  const preview = useRef<Opener>(null)
  const [viewing, setViewing] = useState('')
  const archiveDialog = useRef<Opener>(null)
  const deleteDialog = useRef<Opener>(null)
  const selection = useSelection(posts, '/api/posts/select', (d, ids, selected) => {
    const changed = new Set(ids)
    return { ...d, posts: (d.posts ?? []).map((p) => (changed.has(p.id) ? { ...p, selected } : p)) }
  })

  const all = posts.data?.posts ?? []
  const before = view.age === 'all' ? undefined : yearsAgo(Number(view.age))
  const matching = all.filter(
    (p) =>
      p.caption.toLowerCase().includes(view.query.toLowerCase()) &&
      (!before || new Date(p.takenAt) < before) &&
      (view.show === 'all' || p.selected === (view.show === 'selected')),
  )
  const shown = sorted(matching, sorts, view.sort)
  const pages = usePages(shown, Object.values(view).join('\n'))
  const order = pages.items.map((p) => p.id)
  const chosen = all.filter((p) => p.selected)
  const active = job.state === 'running' || job.state === 'stopping'
  const archive = `Archive ${plural(chosen.length, 'post')}`
  const remove = `Delete ${plural(chosen.length, 'post')}`
  const name = (p: (typeof all)[number]) => p.caption.split('\n')[0].slice(0, 60) || 'No caption'

  async function start(kind: 'archive' | 'delete') {
    selection.setError('')
    try {
      const next = await api<Job>('/api/job', 'POST', { tasks: [{ kind, ids: chosen.map((p) => p.id) }] })
      focusRun()
      setJob(next)
    } catch (e) {
      selection.setError((e as Error).message)
    }
  }

  const hidden = chosen.filter((c) => !shown.some((s) => s.id === c.id)).length
  const included = chosen.map((p) => ({ id: p.id, name: `${name(p)}, ${day(p.takenAt)}`, picture: p.picture }))
  const details = (consequence: string) => (
    <p>
      Includes ticked posts on other pages or hidden by your search or filter. {consequence}
      {job.secondsPerPost > 0 && ` It takes about ${duration(chosen.length * job.secondsPerPost)}.`} You can stop it at any
      point. Removing many posts can get your account restricted.
    </p>
  )

  return (
    <>
      <Header title="Posts" list="posts" resource={posts}>
        Tick posts to archive (you can undo it) or delete (you cannot).
      </Header>
      {job.state !== 'idle' && <JobPanel job={job} stop={stop} dismiss={dismiss} />}
      {posts.error && <ErrorNote message={posts.error} retry={posts.retry} />}
      {!posts.data && posts.loading && <Loading what="your posts" />}

      {posts.data && all.length === 0 && <p className="panel empty">No posts on your profile.</p>}

      {all.length > 0 && (
        <section className="panel">
          <div className="toolbar">
            <Input
              type="search"
              aria-label="Search captions"
              placeholder="Search captions"
              value={view.query}
              onChange={(e) => setView({ ...view, query: e.target.value })}
            />
            <AgeSelect value={view.age} change={(age) => setView({ ...view, age })} />
            <ShowSelect value={view.show} change={(show) => setView({ ...view, show })} />
            <SortSelect value={view.sort} change={(sort) => setView({ ...view, sort })} sorts={sorts} label="Instagram's order" />
          </div>
          <TickedOnly show={view.show} clear={() => setView({ ...view, show: 'all' })} />
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>
                  <label className="hit">
                    <Tick
                      aria-label="All on this page"
                      checked={pages.items.length > 0 && pages.items.every((p) => p.selected)}
                      disabled={!shown.length}
                      change={(checked) => selection.bulk(pages.items, checked)}
                    />
                    <span className="wide">All</span>
                  </label>
                </TableHead>
                <TableHead>Post</TableHead>
                <TableHead>Posted</TableHead>
                <TableHead className="wide">Likes</TableHead>
                <TableHead className="wide">Comments</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {pages.items.map((p) => (
                <TableRow key={p.id} className={p.selected ? 'selected' : undefined}>
                  <TableCell>
                    <label className="hit">
                      <Tick
                        checked={p.selected}
                        change={(checked, shift) => selection.toggle(order, p.id, checked, shift)}
                        aria-label={`Tick ${name(p)}, ${day(p.takenAt)}`}
                      />
                    </label>
                  </TableCell>
                  <TableCell>
                    <div className="post">
                      <button
                        className="thumb"
                        aria-label={`View ${name(p)}, ${day(p.takenAt)}`}
                        onClick={() => {
                          setViewing(p.id)
                          preview.current?.showModal()
                        }}
                      >
                        {p.picture && (
                          <img src={photo(p.picture)} alt="" width="44" height="44" loading="lazy" onError={(e) => (e.currentTarget.hidden = true)} />
                        )}
                      </button>
                      <div>
                        <a href={`https://www.instagram.com/p/${encodeURIComponent(p.code)}/`} target="_blank" rel="noreferrer">
                          {name(p)}
                        </a>
                        <p className="muted narrow">
                          {p.likes} likes · {p.comments} comments
                        </p>
                      </div>
                    </div>
                  </TableCell>
                  <TableCell className="date">{day(p.takenAt)}</TableCell>
                  <TableCell className="wide">{p.likes}</TableCell>
                  <TableCell className="wide">{p.comments}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
          <Pager pages={pages} />
          {!shown.length && <NoMatch what="No posts match this search and filter." clear={() => setView(allPosts)} />}
          <ActionBar
            summary={`${chosen.length} ticked, ${shown.length} of ${all.length} matching`}
            hidden={hidden}
            showTicked={() => setView({ ...allPosts, show: 'selected' })}
            selection={selection}
            items={shown}
            hint={active ? 'A run is in progress; unticking still protects what it has not reached' : chosen.length ? '' : 'Tick posts to archive or delete them'}
            action={chosen.length ? remove : 'Delete'}
            disabled={active || !chosen.length || selection.saving || posts.loading}
            confirm={() => deleteDialog.current?.showModal()}
            other={{ action: chosen.length ? archive : 'Archive', confirm: () => archiveDialog.current?.showModal() }}
          />
        </section>
      )}

      <Preview dialog={preview} all={all} shown={shown} viewing={viewing} view={setViewing}>
        {(p) => (
          <>
            {(p.full || p.picture) && <img src={photo(p.full || p.picture)} alt={name(p)} />}
            <p>{p.caption || 'No caption'}</p>
            <p className="muted">
              {day(p.takenAt)} · {p.likes} likes · {p.comments} comments{p.video && ' · Video, showing its cover'}
            </p>
            <p>
              <a href={`https://www.instagram.com/p/${encodeURIComponent(p.code)}/`} target="_blank" rel="noreferrer">
                Open in Instagram
              </a>
            </p>
            <label className="hit">
              <Tick checked={p.selected} change={(checked) => selection.toggle(order, p.id, checked, false)} />
              Tick to archive or delete
            </label>
          </>
        )}
      </Preview>

      <Confirm dialog={archiveDialog} action={archive} safe confirm={() => void start('archive')} included={included} run>
        {details('You can restore them from the archive in Instagram.')}
      </Confirm>
      <Confirm dialog={deleteDialog} action={remove} confirm={() => void start('delete')} included={included} run>
        {details('Deleting cannot be undone from this app, and likes and comments go with the posts.')}
      </Confirm>
    </>
  )
}
