import { Button } from '@/components/ui/button'
import { useRef, useState } from 'react'
import { api, useResource, type Job } from './api'
import { JobPanel } from './JobPanel'
import { Confirm, ErrorNote, Header, type Opener } from './ui'

function Change({ title, detail, action, path, done, safe, already, busy }: {
  busy: boolean // a run is using the account
  title: string
  detail: string
  action: string
  path: string
  done: string
  safe?: boolean
  already?: boolean // there is nothing left to change
}) {
  const dialog = useRef<Opener>(null)
  const [state, setState] = useState<{ busy?: boolean; done?: boolean; error?: string }>({})

  async function run() {
    setState({ busy: true })
    try {
      await api(path, 'POST')
      setState({ done: true })
    } catch (e) {
      setState({ error: (e as Error).message })
    }
  }

  return (
    <li>
      <div>
        <h2>{title}</h2>
        <p className="muted">{detail}</p>
        <p role="status">{state.done || already ? done : ''}</p>
        {state.error && <ErrorNote message={state.error} />}
      </div>
      <Button variant="outline" size="lg" disabled={busy || state.busy || state.done || already} onClick={() => dialog.current?.showModal()}>
        {state.busy ? 'Working…' : action}
      </Button>
      <Confirm dialog={dialog} action={action} safe={safe} confirm={() => void run()}>
        <p>{detail}</p>
      </Confirm>
    </li>
  )
}

export function Privacy({ job, stop, dismiss }: { job: Job; stop: () => void; dismiss: () => void }) {
  const active = job.state === 'running' || job.state === 'stopping'
  const account = useResource<{ private: boolean }>('/api/privacy')

  return (
    <>
      <Header title="Privacy">One-off changes to the account. Each asks you to confirm.</Header>
      {job.state !== 'idle' && <JobPanel job={job} stop={stop} dismiss={dismiss} />}
      {active && <p className="muted">These can be changed when the run ends.</p>}
      {account.error && <ErrorNote message={account.error} retry={account.retry} />}
      <ul className="panel areas">
        <Change
          busy={active}
          title="Synced contacts"
          detail="Removes the contacts uploaded to Instagram from your phone. Turn syncing off on your phone too, or they are uploaded again."
          action="Disconnect contacts"
          path="/api/privacy/contacts"
          done="Instagram confirmed the contacts are disconnected."
        />
        <Change
          busy={active}
          title="Private account"
          detail="Only people you approve see your posts and stories. You can switch back in Instagram."
          action="Make account private"
          path="/api/privacy/private"
          already={account.data?.private}
          done="Your account is private."
          safe
        />
      </ul>
    </>
  )
}
