import { Fragment, useCallback, useEffect, useRef, useState, useSyncExternalStore } from 'react'
import { api, transition, useResource, type Chats as ChatsData, type Follows as FollowsData, type Job, type Posts as PostsData, type Selection } from './api'
import { allChats, Chats, type ChatView } from './Chats'
import { allPeople, Follows, peopleTicks, type FollowView } from './Follows'
import { allItems, Items, type ItemView } from './Items'
import { groups, listKinds, lists, type ListKind } from './lists'
import { Overview } from './Overview'
import { allPosts, Posts, type PostView } from './Posts'
import { Privacy } from './Privacy'
import { buttonVariants } from '@/components/ui/button'
import { ErrorNote } from './ui'

const nav = [['', ['']], ...groups, ['Account', ['privacy']]] as const

const own = { '': 'Map', chats: 'Chats', follows: 'People', posts: 'Posts', privacy: 'Privacy' }
const names: Record<string, string> = { ...own, ...Object.fromEntries(listKinds.map((k) => [k, lists[k].name])) }

// A block on the map grows into the header of its list, and back.
function subscribe(change: () => void) {
  const morph = () => transition(change)
  addEventListener('hashchange', morph)
  return () => removeEventListener('hashchange', morph)
}

// j and k step through the tick boxes of a list; space ticks.
function stepTicks(e: KeyboardEvent) {
  const to = e.key === 'j' ? 1 : e.key === 'k' ? -1 : 0
  const busy = (e.target as Element).closest('input:not([type=checkbox]), select, textarea, [role=dialog], [role=alertdialog]')
  if (!to || busy || e.metaKey || e.ctrlKey || e.altKey) return
  const ticks = [...document.querySelectorAll<HTMLElement>('[data-tick]')]
  const at = ticks.indexOf(document.activeElement as HTMLElement)
  ticks[at < 0 ? 0 : Math.max(0, Math.min(ticks.length - 1, at + to))]?.focus()
}

const idle: Job = { kind: '', kinds: null, steps: null, step: 0, state: 'idle', done: 0, total: 0, left: 0, last: '', error: '', secondsLeft: 0, secondsPerChat: 0, secondsPerUnfollow: 0, secondsPerPost: 0 }

const focusMain = () => document.getElementById('main')?.focus()

export function App() {
  const hash = useSyncExternalStore(subscribe, () => location.hash)
  const page = hash.slice(2) in names ? hash.slice(2) : ''
  const list = listKinds.find((k) => k === page)
  const [menu, setMenu] = useState(false)
  const [itemViews, setItemViews] = useState<Partial<Record<ListKind, ItemView>>>({})
  const chats = useResource<ChatsData>('/api/chats')
  const follows = useResource<FollowsData>('/api/follows')
  const posts = useResource<PostsData>('/api/posts')
  // Kept here so that filters survive moving between pages.
  const [chatView, setChatView] = useState<ChatView>(allChats)
  const [followView, setFollowView] = useState<FollowView>(allPeople)
  const [postView, setPostView] = useState<PostView>(allPosts)
  // Ticks are stored by the app: this does not ask Instagram for the other lists.
  const selection = useResource<Selection>('/api/selection')
  const [job, setJob] = useState<Job>(idle)
  const [dismissed, setDismissed] = useState('')
  const [error, setError] = useState('')
  const active = job.state === 'running' || job.state === 'stopping'
  const run = `${job.kind} ${job.state} ${job.done} ${job.left} ${job.total}`
  const shownJob: Job = run === dismissed ? { ...job, state: 'idle', done: 0, total: 0, left: 0, last: '', error: '' } : job

  const poll = useCallback(async () => {
    try {
      setJob(await api<Job>('/api/job'))
      setError('')
    } catch (e) {
      setError((e as Error).message)
    }
  }, [])

  useEffect(() => {
    void poll()
    const timer = setInterval(() => void poll(), active ? 3000 : 15000)
    return () => clearInterval(timer)
  }, [active, poll])

  useEffect(() => {
    if (active) setDismissed('')
  }, [active])

  // Removed items leave the server's cache, so reload as the run advances.
  const seen = useRef('')
  const { load: loadChats } = chats
  const { load: loadFollows } = follows
  const { load: loadPosts } = posts
  useEffect(() => {
    if (job.state !== 'idle' && run !== seen.current) {
      // Every list of the run: a step's last removal is reported after the next one starts.
      if (job.kinds?.includes('chats')) void loadChats(false, true)
      if (job.kinds?.some((k) => k === 'unfollow' || k === 'disconnect' || k === 'mutualUnfollow' || k === 'followers')) void loadFollows(false, true)
      if (job.kinds?.some((k) => k === 'archive' || k === 'delete')) void loadPosts(false, true)
    }
    seen.current = run
  }, [run, job.kinds, job.state, loadChats, loadFollows, loadPosts])

  const { load: loadSelection } = selection
  useEffect(() => {
    if (page === '') void loadSelection(false, true)
  }, [page, job.done, job.left, loadSelection])

  const ticks: Record<string, number> = {
    chats: chats.data?.chats?.filter((c) => c.selected).length ?? 0,
    follows: peopleTicks(follows.data).reduce((n, t) => n + t.users.length, 0),
    posts: posts.data?.posts?.filter((p) => p.selected).length ?? 0,
    ...Object.fromEntries(listKinds.map((k) => [k, selection.data?.[k].ids.length ?? 0])),
  }

  // Opening a list from the Overview shows what was counted there.
  function showSelected(key: string) {
    const kind = listKinds.find((k) => k === key)
    if (key === 'chats') setChatView({ ...allChats, show: 'selected' })
    else if (key === 'posts') setPostView({ ...allPosts, show: 'selected' })
    else if (key === 'follows') {
      setFollowView({ ...allPeople, status: 'planned' })
    } else if (kind) setItemViews((v) => ({ ...v, [kind]: { ...allItems, show: 'selected' } }))
  }

  useEffect(() => {
    addEventListener('keydown', stepTicks)
    return () => removeEventListener('keydown', stepTicks)
  }, [])

  useEffect(() => {
    if (!menu) return
    const close = (e: KeyboardEvent) => e.key === 'Escape' && setMenu(false)
    addEventListener('keydown', close)
    return () => removeEventListener('keydown', close)
  }, [menu])

  const previous = useRef(page)
  useEffect(() => {
    if (previous.current === page) return
    previous.current = page
    setMenu(false)
    scrollTo(0, 0)
    focusMain()
  }, [page])

  useEffect(() => {
    document.title = `${active ? `(${job.done}/${job.total}) ` : ''}${names[page]} · Cleanup`
  }, [active, job.done, job.total, page])

  const stop = () =>
    void api<Job>('/api/job', 'DELETE')
      .then(setJob)
      .catch((e: Error) => setError(e.message))
  const dismiss = () => {
    setDismissed(run)
    focusMain()
  }
  const shared = { job: shownJob, stop, dismiss }

  return (
    <div className="shell">
      <a className="skip" href="#main" onClick={(e) => { e.preventDefault(); focusMain() }}>
        Skip to content
      </a>
      <nav className="side" aria-label="Main">
        <strong>Cleanup</strong>
        <button className={buttonVariants({ variant: 'outline', className: 'ml-auto min-[721px]:hidden' })} aria-expanded={menu} aria-controls="pages" onClick={() => setMenu(!menu)}>
          Menu
        </button>
        <div id="pages" className={menu ? 'links open' : 'links'}>
        {nav.map(([group, entries]) => (
          <Fragment key={group}>
            {group && <span className="group">{group}</span>}
            {entries.map((key) => (
              <a key={key} href={`#/${key}`} aria-current={key === page ? 'page' : undefined} onClick={() => setMenu(false)}>
                {key && key !== 'privacy' && <span className="dot" data-list={key} />}
                {names[key]}
                {ticks[key] > 0 && (
                  <span className="tally">
                    {ticks[key]}
                    <span className="sr-only"> planned</span>
                  </span>
                )}
              </a>
            ))}
          </Fragment>
        ))}
        </div>
      </nav>
      <main id="main" tabIndex={-1}>
        {error && <ErrorNote message={error} />}
        {page === '' && (
          <Overview
            chats={chats}
            follows={follows}
            posts={posts}
            selection={selection}
            {...shared}
            showSelected={showSelected}
          />
        )}
        {page === 'chats' && <Chats chats={chats} setJob={setJob} view={chatView} setView={setChatView} {...shared} />}
        {page === 'follows' && <Follows follows={follows} setJob={setJob} view={followView} setView={setFollowView} {...shared} />}
        {page === 'posts' && <Posts posts={posts} setJob={setJob} view={postView} setView={setPostView} {...shared} />}
        {page === 'privacy' && <Privacy {...shared} />}
        {list && (
          <Items
            key={list}
            kind={list}
            setJob={setJob}
            view={itemViews[list] ?? allItems}
            onTicks={(loaded, ticked) =>
              // Ticks beyond what has been read are kept.
              selection.set((s) => ({
                ...s,
                [list]: { read: loaded.length, ids: [...s[list].ids.filter((id) => !loaded.includes(id)), ...ticked] },
              }))
            }
            setView={(view) => setItemViews((v) => ({ ...v, [list]: view }))}
            {...shared}
          />
        )}
      </main>
    </div>
  )
}
