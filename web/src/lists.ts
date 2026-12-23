// The lists that share one page: what each one removes and what to say about it.
export type ListKind = 'likes' | 'saved' | 'tagged' | 'highlights' | 'stories' | 'groups'

type List = {
  name: string
  layout: 'grid' | 'rows'
  intro: string
  verb: string
  one: string
  many: string
  consequence: string
  running: string
  done: string
}

export const lists: Record<ListKind, List> = {
  groups: {
    name: 'Group chats', layout: 'rows', intro: 'Tick the groups to leave. Oldest first.',
    verb: 'Leave', one: 'group', many: 'groups', running: 'Leaving groups', done: 'left',
    consequence: 'Someone in the group has to add you again.',
  },
  stories: {
    name: 'Story archive', layout: 'grid', intro: 'Tick the archived stories to delete. Oldest first.',
    verb: 'Delete', one: 'story', many: 'stories', running: 'Deleting stories', done: 'deleted',
    consequence: 'Deleting cannot be undone from this app, and a story in a highlight goes from there too.',
  },
  highlights: {
    name: 'Highlights', layout: 'grid', intro: 'Tick the highlights to delete from your profile.',
    verb: 'Delete', one: 'highlight', many: 'highlights', running: 'Deleting highlights', done: 'deleted',
    consequence: 'Deleting a highlight cannot be undone.',
  },
  tagged: {
    name: 'Tagged photos', layout: 'grid', intro: 'Tick the posts you want your tag removed from.',
    verb: 'Untag', one: 'post', many: 'posts', running: 'Removing tags', done: 'untagged',
    consequence: 'The posts stay with their owners. Only your tag goes, and only they can add it again.',
  },
  likes: {
    name: 'Likes', layout: 'grid', intro: 'Tick the posts to unlike.',
    verb: 'Unlike', one: 'post', many: 'posts', running: 'Unliking posts', done: 'unliked',
    consequence: 'To like a post again you would have to find it yourself.',
  },
  saved: {
    name: 'Saved', layout: 'grid', intro: 'Tick the posts to remove from your saved ones.',
    verb: 'Unsave', one: 'post', many: 'posts', running: 'Unsaving posts', done: 'unsaved',
    consequence: 'To save a post again you would have to find it yourself.',
  },
}

export const listKinds = Object.keys(lists) as ListKind[]

export const count = (kind: ListKind, n: number) => `${n} ${n === 1 ? lists[kind].one : lists[kind].many}`

// The sidebar and the Overview follow the same groups and order.
export const groups = [
  ['Connections', ['follows']],
  ['Messages', ['chats', 'groups']],
  ['Your content', ['posts', 'stories', 'highlights', 'tagged']],
  ['Activity', ['likes', 'saved']],
] as const
