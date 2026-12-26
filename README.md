# instasweep

A local web app to clean up your own Instagram account: see what is there, tick what to remove, remove it. Nothing runs on a hosted service.

> **Use at your own risk.** It uses Instagram's private API, so your account can be restricted and endpoints can stop working. Removals cannot be undone, and none is yet confirmed to work on a real account. Download a copy of your data from Instagram first.

## What it does

- Compares followers and following, and plans one action per account: unfollow, remove follower, both, or keep.
- Deletes chats from your side and leaves group chats.
- Archives or deletes posts.
- Removes followers, likes, saved posts, photo tags, highlights and archived stories.
- Disconnects synced contacts and makes the account private.

Only ticked items are removed, one at a time and slowly, and the queue stops at the first error. Big runs take hours.

## Run it

You need Go 1.26+, Node 24+ and Chrome.

```sh
git clone https://github.com/x4b1/instasweep.git
cd instasweep
make run
```

Sign in to Instagram in the Chrome window that opens, then visit <http://localhost:3000>.

| Flag | Default | |
|---|---|---|
| `-port` | `3000` | Port, on localhost only |
| `-sessionFile` | `~/.instasweep` | Where your session is kept; ticks are saved next to it |

The session file gives access to your account: don't share it.

## Develop

`make test`, `make lint` and `make build`. See [CONTRIBUTING.md](CONTRIBUTING.md), [PRODUCT.md](PRODUCT.md) and [DESIGN.md](DESIGN.md).
