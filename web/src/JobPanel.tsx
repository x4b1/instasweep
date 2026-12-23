import { Progress } from '@/components/ui/progress'
import { Button } from '@/components/ui/button'
import { useEffect, useRef } from 'react'
import { duration, type Job, type Kind } from './api'
import { listKinds, lists } from './lists'
import { ErrorText, focusRun, runFocus } from './ui'

const titles: Record<Job['state'], string> = {
  idle: '',
  running: 'Working',
  stopping: 'Stopping',
  finished: 'Run finished',
  stopped: 'Run stopped',
  failed: 'The run stopped on an error',
}

const kinds = {
  chats: { running: 'Deleting chats', done: 'deleted', left: 'unticked, new message or already gone' },
  unfollow: { running: 'Unfollowing', done: 'unfollowed', left: 'unticked, follows you or already unfollowed' },
  disconnect: { running: 'Removing mutual follows', done: 'removed both ways', left: 'unticked or no longer connected' },
  mutualUnfollow: { running: 'Unfollowing mutual follows', done: 'unfollowed', left: 'unticked or already unfollowed' },
  followers: { running: 'Removing followers', done: 'removed', left: 'unticked or already gone' },
  archive: { running: 'Archiving posts', done: 'archived', left: 'unticked or already gone' },
  delete: { running: 'Deleting posts', done: 'deleted', left: 'unticked or already gone' },
  ...Object.fromEntries(listKinds.map((k) => [k, { ...lists[k], left: 'unticked or already gone' }])),
} as Record<Kind, { running: string; done: string; left: string }>

export function JobPanel({ job, stop, dismiss }: { job: Job; stop: () => void; dismiss: () => void }) {
  const active = job.state === 'running' || job.state === 'stopping'
  const words = kinds[job.kind || 'chats']
  const steps = job.kinds?.length ?? 1
  const at = !active && job.state !== 'finished' && steps > 1 ? `: ${words.running}` : ''
  const title =
    (job.state === 'running' ? words.running : titles[job.state]) +
    (steps > 1 && job.state !== 'finished' ? ` (step ${job.step} of ${steps}${at})` : '')
  const remaining = job.total - job.done - job.left
  const heading = useRef<HTMLHeadingElement>(null)
  // After the render, so that the panel exists to be scrolled to.
  useEffect(() => {
    if (!runFocus.wanted) return
    runFocus.wanted = false
    heading.current?.focus()
  })
  return (
    <section className={`panel job ${job.state}`} aria-labelledby="job-title">
      <div className="job-head">
        <div>
          {/* Only the title is announced: the counts change every few seconds. */}
          <div aria-live="polite">
            <h2 id="job-title" ref={heading} tabIndex={-1}>{title}</h2>
          </div>
          <p className="muted">
            {`${job.done} of ${job.total} ${steps > 1 ? 'removed' : words.done}`}
            {job.left > 0 &&
              `, ${job.left} left alone (${steps > 1 ? 'unticked, gone or changed' : words.left})`}
            {job.state === 'running' && job.secondsLeft > 0 && `, about ${duration(job.secondsLeft)} left`}
            {job.last && `. Last: ${job.last}`}
          </p>
          {(job.state === 'failed' || job.state === 'stopped') && remaining > 0 && (
            <p>{remaining} not removed. They stay ticked, so you can run them again later.</p>
          )}
          {!active && steps > 1 && (
            <ul className="tallies">
              {job.kinds?.map((kind, i) => {
                const tally = job.steps?.[i]
                return (
                  <li key={kind}>
                    {kinds[kind].running}: {tally?.done ?? 0} {kinds[kind].done}
                    {!!tally?.left && `, ${tally.left} left alone`}
                  </li>
                )
              })}
            </ul>
          )}
        </div>
        {active && (
          <Button variant="outline" size="lg" onClick={() => { focusRun(); stop() }} disabled={job.state === 'stopping'}>
            Stop
          </Button>
        )}
        {!active && <Button variant="outline" size="lg" onClick={dismiss}>Dismiss</Button>}
      </div>
      {active && <Progress value={job.done + job.left} max={job.total || 1} aria-label="Run progress" />}
      {job.error && (
        <div role="alert">
          <ErrorText raw={job.error} />
        </div>
      )}
    </section>
  )
}
