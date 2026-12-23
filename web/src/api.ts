import { useCallback, useEffect, useState } from 'react'
import { flushSync } from 'react-dom'
import type { ListKind } from './lists'

export type Chat = { id: string; name: string; username: string; lastActivity: string; request: boolean; selected: boolean }
export type Chats = { chats: Chat[] | null; readAt: string }
export type Post = { full: string; video: boolean; id: string; code: string; caption: string; picture: string; takenAt: string; likes: number; comments: number; selected: boolean }
export type Posts = { posts: Post[] | null; readAt: string }
export type User = { id: string; username: string; fullname: string; picture: string }
export type Follows = { notFollowingBack: User[] | null; notFollowedBack: User[] | null; mutual: User[] | null; selected: string[] | null; selectedMutual: string[] | null; selectedMutualUnfollow: string[] | null; selectedFollowers: string[] | null; keep: string[] | null; readAt: string }
export type Item = { id: string; title: string; subtitle: string; picture: string; full: string; video: boolean; url: string; takenAt: string }
export type Items = { items: (Item & { selected: boolean })[]; more: boolean; readAt: string }
export type Selection = Record<ListKind, { ids: string[]; read: number | null; more: boolean }>
export type Kind = 'chats' | 'unfollow' | 'disconnect' | 'mutualUnfollow' | 'followers' | 'archive' | 'delete' | ListKind
export type Task = { kind: Kind; ids: string[] }
export type Job = {
  kind: '' | Kind
  kinds: Kind[] | null
  steps: { done: number; left: number }[] | null
  step: number
  state: 'idle' | 'running' | 'stopping' | 'finished' | 'stopped' | 'failed'
  done: number
  total: number
  left: number
  last: string
  error: string
  secondsLeft: number
  secondsPerChat: number
  secondsPerUnfollow: number
  secondsPerPost: number
}

export async function api<T>(path: string, method = 'GET', body?: unknown): Promise<T> {
  let res: Response
  try {
    res = await fetch(path, { method, body: body === undefined ? undefined : JSON.stringify(body) })
  } catch {
    throw new Error('Cannot reach the app. Check that it is still running in your terminal.')
  }
  if (res.status === 401) {
    throw new Error('Your Instagram session expired. Restart the app in your terminal and sign in again.')
  }
  if (!res.ok) throw new Error((await res.text()).trim() || res.statusText)
  return (res.status === 204 ? undefined : await res.json()) as T
}

// explain turns a technical error into a next step; detail is what to disclose.
export function explain(raw: string): { message: string; detail?: string; limited?: boolean } {
  const known: [RegExp, string][] = [
    [/feedback_required|challenge|checkpoint|spam|status 429|please wait/i, 'Instagram is limiting your account. Wait at least a day before trying again.'],
    [/login_required|not authenticated/i, 'Your Instagram session expired. Restart the app in your terminal and sign in again.'],
    [/dial tcp|no such host|timeout|deadline|connection re/i, 'Could not reach Instagram. Check your connection and try again.'],
    [/unexpected response|json:|invalid character|status \d{3}|too many pages/i, 'Instagram sent an answer this app did not understand. Try again later.'],
  ]
  const match = known.find(([pattern]) => pattern.test(raw))
  return match ? { message: match[1], detail: raw, limited: match === known[0] } : { message: raw }
}

// transition morphs the page from before to after the change, where the browser can.
export function transition(change: () => void) {
  if (!document.startViewTransition || matchMedia('(prefers-reduced-motion: reduce)').matches) change()
  else {
    // A transition that starts before the last one ends cuts it short; that is not an error.
    document.startViewTransition(() => flushSync(change)).ready.catch(() => {})
  }
}

export type Resource<T> = {
  data?: T
  error?: string
  loading: boolean
  load: (refresh?: boolean, quiet?: boolean) => Promise<void>
  retry: () => void
  set: (update: (data: T) => T) => void
}

export function useResource<T>(path: string): Resource<T> {
  const [state, setState] = useState<{ data?: T; error?: string; loading: boolean; refresh?: boolean }>({ loading: true })

  const load = useCallback(
    async (refresh = false, quiet = false) => {
      if (!quiet) setState((s) => ({ ...s, loading: true, error: undefined }))
      try {
        const data = await api<T>(refresh ? `${path}?refresh=1` : path)
        const show = () => setState({ data, loading: false })
        // A quiet reload follows a removal: what left animates out.
        if (quiet) transition(show)
        else show()
      } catch (e) {
        setState((s) => ({ ...s, error: (e as Error).message, loading: false, refresh }))
      }
    },
    [path],
  )

  useEffect(() => {
    void load()
  }, [load])

  const set = useCallback((update: (data: T) => T) => {
    setState((s) => (s.data === undefined ? s : { ...s, data: update(s.data) }))
  }, [])

  return { ...state, load, set, retry: () => void load(state.refresh) }
}

export function duration(seconds: number) {
  const minutes = Math.max(1, Math.round(seconds / 60))
  if (minutes < 60) return `${minutes} min`
  return `${Math.floor(minutes / 60)} h ${minutes % 60} min`
}

export const photo = (url: string) => `/profile-photo?url=${encodeURIComponent(url)}`
export const yearsAgo = (years: number) => new Date(new Date().setMonth(new Date().getMonth() - years * 12))
export const plural = (n: number, word: string) => `${n} ${word}${n === 1 ? '' : 's'}`
export const day = (iso: string) => (iso.startsWith('0001') ? 'Unknown' : iso.slice(0, 10))

export function when(iso: string) {
  const date = new Date(iso)
  const time = date.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
  return date.toDateString() === new Date().toDateString() ? time : `${date.toLocaleDateString()} ${time}`
}
