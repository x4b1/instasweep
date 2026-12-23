# Backend standards

`make test` and `make lint` must pass before a change is done.

## Layout

One package per concept. Dependencies only point downwards.

| Layer | Package | Owns |
|---|---|---|
| Wiring | `cmd/instasweep` | flags, login, building everything (`wire.go`) |
| HTTP | `internal/server` | routes, request and response shapes, protection; no rules of its own |
| Features | `internal/chats`, `posts`, `follows`, `collections` | listing, caching, ticking and removing one kind of thing |
| Foundations | `internal/instagram` | talking to Instagram, and nothing else |
| | `internal/selection` | the file of ticks |
| | `internal/job` | running removals one at a time, paced |
| | `internal/browser` | signing in |

Features do not import each other or HTTP. Foundations import nothing from this module.
`.golangci.yml` enforces both.

## Adding something that can be removed

1. Put the Instagram calls in `internal/instagram`.
2. A new collection only needs adding to `internal/collections`. Anything else gets its own
   package with `Service`, `NewService`, `List`, `Select` and a `Step` method.
3. Register the step and its pace in `cmd/instasweep/wire.go`, and the routes in `internal/server`.

## Code

- A feature declares the `Client` interface it needs; `instagram.Client` satisfies it.
- A reply from Instagram that we do not understand is an error, never an empty list or a success.
- A removal in flight is not cancelled (`context.WithoutCancel`): we would not know if it happened.
- What is ticked must survive restarts, errors and format changes.
- Wrap errors with `%w`. Errors callers act on are exported `Err...` values.
- Comments say why, not what.
- Each package tests itself with a small fake of its `Client`.
