import { useEffect, useImperativeHandle, useRef, useState, type ReactNode, type RefObject } from 'react'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { AlertDialog, AlertDialogCancel, AlertDialogContent, AlertDialogFooter, AlertDialogHeader, AlertDialogTitle } from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Dialog, DialogContent, DialogTitle } from '@/components/ui/dialog'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { Skeleton } from '@/components/ui/skeleton'
import { api, explain, photo, when, type Resource } from './api'

// Opener is how a page opens a dialog it holds a ref to.
export type Opener = { showModal: () => void; close: () => void }

// Tick is every checkbox of a list. j and k move between them.
export function Tick({ change, ...props }: {
  checked: boolean
  disabled?: boolean
  tabIndex?: number
  'aria-label'?: string
  change: (checked: boolean, shift: boolean) => void
}) {
  return <Checkbox data-tick onCheckedChange={(checked, { event }) => change(checked, (event as MouseEvent).shiftKey)} {...props} />
}

export function Header({ title, list, slim, resource, covers, children }: {
  title: string
  list?: string // its colour
  slim?: boolean // one low row, for pages that are mostly list
  covers?: string // what the reading time and Refresh apply to, when not the whole page
  resource?: { data?: { readAt: string }; loading: boolean; load: (refresh?: boolean) => unknown }
  children?: ReactNode
}) {
  return (
    <header className={slim ? 'page-head slim' : 'page-head'} data-list={list} style={list ? { viewTransitionName: `list-${list}` } : undefined}>
      <div>
        <h1>{title}</h1>
        {children && <p className="muted">{children}</p>}
      </div>
      {/* After a failed read, the error note's Try again is the only retry. */}
      {resource && (resource.data || resource.loading) && (
        <div className="refresh">
          {resource.data && <span className="muted">{covers ? `${covers} read at` : 'Read at'} {when(resource.data.readAt)}</span>}
          <Button variant="outline" size="lg" onClick={() => void resource.load(true)} disabled={resource.loading}>
            {resource.loading ? 'Reading…' : 'Refresh'}
          </Button>
        </div>
      )}
    </header>
  )
}

export function ErrorText({ raw }: { raw: string }) {
  const { message, detail } = explain(raw)
  return (
    <div>
      <span>{message}</span>
      {detail && (
        <details>
          <summary>Technical detail</summary>
          {detail}
        </details>
      )}
    </div>
  )
}

export function ErrorNote({ message, retry }: { message: string; retry?: () => void }) {
  // Asking again at once would only make a limit worse.
  const limited = explain(message).limited
  return (
    <Alert variant="destructive" className="border-destructive/40 bg-[#fef2f2]">
      <AlertDescription className="flex items-center justify-between gap-3">
        <ErrorText raw={message} />
        {retry && !limited && (
          <Button variant="outline" onClick={retry}>
            Try again
          </Button>
        )}
      </AlertDescription>
    </Alert>
  )
}

export function Loading({ what }: { what: string }) {
  const [seconds, setSeconds] = useState(0)
  useEffect(() => {
    const timer = setInterval(() => setSeconds((s) => s + 1), 1000)
    return () => clearInterval(timer)
  }, [])

  return (
    <div className="panel">
      <p role="status">Reading {what} from Instagram. Large lists can take several minutes.</p>
      <p className="muted">
        {Math.floor(seconds / 60)}:{String(seconds % 60).padStart(2, '0')} so far. You can use other pages meanwhile.
      </p>
      <Skeleton className="h-4 w-full" />
      <Skeleton className="h-4 w-full" />
      <Skeleton className="h-4 w-2/3" />
    </div>
  )
}

// useSelection shows a choice at once, can undo a bulk one, and reloads if the server did not save.
export function useSelection<T>(
  resource: Resource<T>,
  path: string,
  apply: (data: T, ids: string[], selected: boolean) => T,
) {
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(0)
  const [undo, setUndo] = useState<{ ids: string[]; selected: boolean }>()
  const last = useRef<string>(undefined)

  async function save(ids: string[], selected: boolean) {
    resource.set((d) => apply(d, ids, selected))
    setError('')
    setSaving((n) => n + 1)
    try {
      await api(path, 'POST', { ids, selected })
    } catch (e) {
      setError(`Your choice was not saved. ${(e as Error).message}`)
      // Show what the server really has.
      await resource.load(false, true)
    } finally {
      setSaving((n) => n - 1)
    }
  }

  return {
    error,
    setError,
    saving: saving > 0,
    // bulk changes only the items that differ, so undo restores exactly what was there.
    bulk(items: { id: string; selected: boolean }[], selected: boolean) {
      const ids = items.filter((i) => i.selected !== selected).map((i) => i.id)
      if (!ids.length) return
      setUndo({ ids, selected: !selected })
      void save(ids, selected)
    },
    // toggle extends from the previous tick when shift is held.
    toggle(order: string[], id: string, selected: boolean, shift: boolean) {
      const from = order.indexOf(last.current ?? '')
      const to = order.indexOf(id)
      last.current = id
      void save(shift && from >= 0 ? order.slice(Math.min(from, to), Math.max(from, to) + 1) : [id], selected)
    },
    undo: undo && {
      label: `Undo last bulk change (${undo.ids.length})`,
      run() {
        setUndo(undefined)
        void save(undo.ids, undo.selected)
      },
    },
  }
}

const pageSize = 50

// usePages cuts a list into pages, going back to the first when the filters (key) change.
export function usePages<T>(items: T[], key: string) {
  const [state, setState] = useState({ key, page: 0 })
  const count = Math.max(1, Math.ceil(items.length / pageSize))
  // Clamped: a run removes items and can empty the last page.
  const page = state.key === key ? Math.min(state.page, count - 1) : 0
  return {
    items: items.slice(page * pageSize, (page + 1) * pageSize),
    page,
    count,
    go: (to: number) => setState({ key, page: to }),
  }
}

export function Pager({ pages }: { pages: { page: number; count: number; go: (to: number) => void } }) {
  if (pages.count < 2) return null
  const go = (to: number, button: HTMLElement) => {
    pages.go(to)
    button.closest('section')?.scrollIntoView()
  }
  return (
    <nav className="pager" aria-label="Pages">
      <Button variant="outline" onClick={(e) => go(pages.page - 1, e.currentTarget)} disabled={pages.page === 0}>
        Previous
      </Button>
      <span className="muted" aria-live="polite">
        Page {pages.page + 1} of {pages.count}
      </span>
      <Button variant="outline" onClick={(e) => go(pages.page + 1, e.currentTarget)} disabled={pages.page === pages.count - 1}>
        Next
      </Button>
    </nav>
  )
}

export function ActionBar({ summary, selection, items, hidden, showTicked, hint, action, disabled, confirm, other }: {
  summary: string
  selection: ReturnType<typeof useSelection>
  items: { id: string; selected: boolean }[]
  hidden: number // ticked but not matching the search and filters
  showTicked: () => void
  hint: string
  action: string
  disabled: boolean
  confirm: () => void
  other?: { action: string; confirm: () => void } // a reversible alternative to the action
}) {
  return (
    <div className="actionbar">
      {selection.error && <ErrorNote message={selection.error} />}
      <p className="muted" aria-live="polite">
        {summary}
        {hint && `. ${hint}`}
      </p>
      {hidden > 0 && (
        <p className="row">
          <strong>{hidden} ticked {hidden === 1 ? 'is' : 'are'} hidden by your search or filter.</strong>
          <Button variant="outline" onClick={showTicked}>Show ticked</Button>
        </p>
      )}
      <div className="row">
        <Button variant="outline" size="lg" onClick={() => selection.bulk(items, true)} disabled={!items.length}>
          Tick all {items.length} matching
        </Button>
        <Button variant="outline" size="lg" onClick={() => selection.bulk(items, false)} disabled={!items.some((i) => i.selected)}>
          Untick matching
        </Button>
        {selection.undo && (
          <Button variant="ghost" size="lg" onClick={selection.undo.run}>{selection.undo.label}</Button>
        )}
        {other && (
          <Button variant="outline" size="lg" className="push" disabled={disabled} onClick={other.confirm}>
            {other.action}
          </Button>
        )}
        <Button size="lg" className={other ? 'danger' : 'danger push'} disabled={disabled} onClick={confirm}>
          {action}
        </Button>
      </div>
    </div>
  )
}

// The run panel takes focus when it next renders. Call before storing the new job.
export const runFocus = { wanted: false }
export const focusRun = () => {
  runFocus.wanted = true
}

export function PageCheck({ items, selection }: {
  items: { id: string; selected: boolean }[]
  selection: ReturnType<typeof useSelection>
}) {
  return (
    <label className="hit" title="Shift-click two ticks to tick everything between them">
      <Tick
        checked={items.length > 0 && items.every((i) => i.selected)}
        disabled={!items.length}
        change={(checked) => selection.bulk(items, checked)}
      />
      Tick this page
      <span className="muted shift">Shift-click for a range</span>
    </label>
  )
}

export function AgeSelect({ value, change, label = 'Posted' }: { value: string; change: (v: string) => void; label?: string }) {
  return (
    <NativeSelect aria-label={label} value={value} onChange={(e) => change(e.target.value)}>
      <NativeSelectOption value="all">{label}: any time</NativeSelectOption>
      <NativeSelectOption value="0.5">Over 6 months ago</NativeSelectOption>
      <NativeSelectOption value="1">Over 1 year ago</NativeSelectOption>
      <NativeSelectOption value="2">Over 2 years ago</NativeSelectOption>
      <NativeSelectOption value="3">Over 3 years ago</NativeSelectOption>
      <NativeSelectOption value="5">Over 5 years ago</NativeSelectOption>
    </NativeSelect>
  )
}

export function ShowSelect({ value, change }: { value: string; change: (v: string) => void }) {
  return (
    <NativeSelect aria-label="Ticked or not" value={value} onChange={(e) => change(e.target.value)}>
      <NativeSelectOption value="all">Ticked or not</NativeSelectOption>
      <NativeSelectOption value="selected">Ticked only</NativeSelectOption>
      <NativeSelectOption value="unselected">Not ticked</NativeSelectOption>
    </NativeSelect>
  )
}

export type Sorts<T> = Record<string, { label: string; by: (a: T, b: T) => number }>

// sorted keeps the order the app was given until another one is picked.
export const sorted = <T,>(items: T[], sorts: Sorts<T>, key: string) => (sorts[key] ? [...items].sort(sorts[key].by) : items)

export function SortSelect<T>({ value, change, sorts, label }: {
  value: string
  change: (v: string) => void
  sorts: Sorts<T>
  label: string // what the order the app was given is
}) {
  return (
    <NativeSelect aria-label="Sort" value={value} onChange={(e) => change(e.target.value)}>
      <NativeSelectOption value="">{label}</NativeSelectOption>
      {Object.entries(sorts).map(([key, sort]) => (
        <NativeSelectOption key={key} value={key}>
          {sort.label}
        </NativeSelectOption>
      ))}
    </NativeSelect>
  )
}

export function TickedOnly({ show, clear }: { show: string; clear: () => void }) {
  if (show !== 'selected') return null
  return (
    <p className="row">
      Showing ticked only. <Button variant="outline" onClick={clear}>Show all</Button>
    </p>
  )
}

export function NoMatch({ what, clear }: { what: string; clear: () => void }) {
  return (
    <div className="empty">
      <p>{what}</p>
      <Button variant="outline" onClick={clear}>Clear search and filters</Button>
    </div>
  )
}

export type Named = { id: string; name: string; picture?: string }

export function Included({ items, open }: { items: Named[]; open?: boolean }) {
  return (
    <details open={open}>
      <summary>Show what is included ({items.length})</summary>
      <ul className="included" tabIndex={0}>
        {items.map((i) => (
          <li key={i.id}>
            {i.picture && <img src={photo(i.picture)} alt="" width="32" height="32" loading="lazy" />}
            {i.name}
          </li>
        ))}
      </ul>
    </details>
  )
}

// Nobody knows the limit Instagram applies, so this only advises.
const largeRun = 50

export function RunAdvice({ count }: { count: number }) {
  return (
    <>
      {count > largeRun && (
        <p>
          <strong>This is a large run.</strong> Instagram does not publish its limits: try a small batch first.
        </p>
      )}
      <p className="muted">
        Keep the app running in your terminal and this computer awake. A run does not resume after a restart; what was not
        removed stays marked.
      </p>
    </>
  )
}

export function Confirm({ dialog, action, confirm, safe, included, run, children }: {
  dialog: RefObject<Opener | null>
  action: string
  confirm: () => void
  safe?: boolean // nothing is lost, so no red
  included?: Named[] // everything the action covers
  run?: boolean // starts a background run
  children: ReactNode
}) {
  const [open, setOpen] = useState(false)
  useImperativeHandle(dialog, () => ({ showModal: () => setOpen(true), close: () => setOpen(false) }), [])

  return (
    <AlertDialog open={open} onOpenChange={setOpen}>
      {/* The first button, Cancel, takes the focus. */}
      <AlertDialogContent className="max-h-[85vh] overflow-y-auto data-[size=default]:sm:max-w-md" style={{ overflowWrap: 'anywhere' }}>
        <AlertDialogHeader>
          <AlertDialogTitle>{action}?</AlertDialogTitle>
        </AlertDialogHeader>
        <div className="flex min-w-0 flex-col gap-3">
          {included && <Included items={included} open={included.length <= 10} />}
          {children}
          {run && <RunAdvice count={included?.length ?? 0} />}
        </div>
        <AlertDialogFooter>
          <AlertDialogCancel size="lg">Cancel</AlertDialogCancel>
          <Button
            size="lg"
            className={safe ? undefined : 'danger'}
            onClick={() => {
              setOpen(false)
              confirm()
            }}
          >
            {action}
          </Button>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}

// Preview shows one item at a time and steps through the ones matching the filters.
export function Preview<T extends { id: string }>({ dialog, all, shown, viewing, view, children }: {
  dialog: RefObject<Opener | null>
  all: T[]
  shown: T[]
  viewing: string
  view: (id: string) => void
  children: (item: T) => ReactNode
}) {
  const item = all.find((i) => i.id === viewing)
  // Remembered: unticking under "Ticked only" drops the item from those shown.
  const last = useRef(0)
  const found = shown.findIndex((i) => i.id === viewing)
  if (found >= 0) last.current = found
  const previous = shown[(found >= 0 ? found : last.current) - 1]
  const next = shown[found >= 0 ? found + 1 : last.current]
  const close = useRef<HTMLButtonElement>(null)
  useImperativeHandle(dialog, () => ({ showModal() {}, close: () => view('') }), [view])
  // A button that becomes disabled drops the focus.
  useEffect(() => {
    if (viewing && document.activeElement === document.body) close.current?.focus()
  }, [viewing])

  return (
    <Dialog open={!!item} onOpenChange={(open) => !open && view('')}>
      <DialogContent
        className="max-h-[92vh] overflow-y-auto sm:max-w-xl"
        showCloseButton={false}
        onKeyDown={(e) => {
          const to = e.key === 'ArrowLeft' ? previous : e.key === 'ArrowRight' ? next : undefined
          if (to) view(to.id)
        }}
      >
        <DialogTitle className="sr-only">Preview</DialogTitle>
        {item && (
          <div className="preview flex min-w-0 flex-col gap-2">
            {children(item)}
            <div className="row mt-3">
              <Button variant="outline" size="lg" onClick={() => previous && view(previous.id)} disabled={!previous}>
                Previous
              </Button>
              <Button variant="outline" size="lg" onClick={() => next && view(next.id)} disabled={!next}>
                Next
              </Button>
              <Button variant="outline" size="lg" className="ml-auto" ref={close} onClick={() => view('')}>
                Close
              </Button>
            </div>
          </div>
        )}
      </DialogContent>
    </Dialog>
  )
}
