# Notes — learning Go with Laravel for Go

A small, complete notes application written while learning Go. Built with [Laravel for Go](https://laravel.com/go/docs) (Inertia + React + TypeScript + Tailwind), backed by PostgreSQL.

The point is not the app. The point is that every layer is exercised end to end — routes, validated handlers, models, migrations, Inertia pages, and tests — until the framework stops feeling like magic.

![Notes app](docs/screenshot.png)

## What it does

- **Create** a note with validation (required, max 100 characters)
- **List** notes with a checked/unchecked state, struck through when done
- **Edit** a note inline, with the same validation and error handling as create
- **Toggle** done/undone per note
- **Delete** a note
- Server-rendered on first load, client-side navigations after that (Inertia)
- Validation errors and the 404 for a missing note come from the framework, not hand-rolled checks

## Stack

| Layer | Choice |
| --- | --- |
| Language | Go 1.27 |
| Framework | [Laravel for Go](https://laravel.com/go/docs) v0.2.0 |
| Database | PostgreSQL 17 |
| Frontend | Inertia v3 + React + TypeScript |
| Styling | Tailwind CSS v4 (via Vite Plus) |
| Sessions / cache / queue | Database driver |
| Tests | `go test` + `laraveltest` (real HTTP requests, real database) |

## Architecture

```mermaid
flowchart LR
    browser[Browser] -->|GET /notes| index[handlers/notes.Index]
    browser -->|POST /notes| store[handlers/notes.Store]
    browser -->|PATCH /notes/:id| update[handlers/notes.Update]
    browser -->|PATCH /toggle-notes/:id| toggle[handlers/notes.ToggleDone]
    browser -->|DELETE /notes/:id| del[handlers/notes.Delete]

    index --> model[models.Notes]
    store --> model
    update --> model
    toggle --> model
    del --> model

    model --> pg[(PostgreSQL)]
    index -->|inertia.Render| page[resources/js/pages/Notes.tsx]
    store -->|redirect| page
    update -->|redirect| page
    toggle -->|redirect| page
    del -->|redirect| page
```

Every mutation redirects back to the index, so the page's props are the single source of truth — no client-side state to keep in sync.

## Routes

| Method | URI | Handler | Purpose |
| --- | --- | --- | --- |
| `GET` | `/notes` | `notes.Index` | List notes, newest first |
| `POST` | `/notes` | `notes.Store` | Create a note |
| `PATCH` | `/notes/{note}` | `notes.Update` | Edit a note's text |
| `PATCH` | `/toggle-notes/{note}` | `notes.ToggleDone` | Mark done / not done |
| `DELETE` | `/notes/{note}` | `notes.Delete` | Delete a note |

`{note}` is resolved by `model.FromRoute[models.Notes]`, which parses the parameter into the model's key type and returns a 404 when the row does not exist — so no handler does its own ID parsing or existence checks.

## Project layout

```
bootstrap/app.go              application wiring: drivers, migrations, middleware, services
routes/web.go                 web routes
handlers/notes/notes.go       Index, Store, Update, ToggleDone, Delete + validation structs
models/notes.go               model definition
database/migrations/          schema, including the notes table
resources/js/pages/Notes.tsx  the page: create form, list, inline editor, toggle, delete
tests/feature/notes_test.go   feature tests for every mutation
```

## Running it locally

Requirements: Go 1.27+, Node 20+, PostgreSQL 17 (or Docker).

```sh
# 1. database
docker run --name notes-postgres -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=laravel-go -p 5432:5432 -d postgres:17

# 2. environment
cp .env.example .env
# set DATABASE_URL=postgres://postgres:postgres@127.0.0.1/laravel-go
# generate APP_KEY:  laravel key:generate

# 3. dependencies
go mod download
npm install

# 4. schema
laravel migrate

# 5. serve + queue worker + vite, all together
npm run dev            # http://localhost:8000
```

`npm run dev` runs three processes with `concurrently`: the Go server (via `air`, hot reload), a `queue:work` worker, and Vite.

## Tests

```sh
go test ./...                    # all tests
go test ./tests/feature -run Notes -v
```

The suite covers the behaviour, not the framework:

| Test | Covers |
| --- | --- |
| `TestStoringANoteShowsItOnTheNotesPage` | create → redirect → appears in the page props |
| `TestAStoredNoteStartsUnfinished` | new notes default to `isDone: false` |
| `TestStoringANoteRequiresText` | empty text redirects back with errors |
| `TestUpdatingANoteChangesItOnThePage` | edit persists |
| `TestUpdatingANoteRequiresText` | edit validation failure |
| `TestTogglingANoteMarksItDoneAndBack` | both directions of the toggle |
| `TestDeletingANoteRemovesItFromThePage` | delete removes the row |
| `TestDeletingAMissingNoteReturnsNotFound` | unknown id → 404 |

Each test runs a real HTTP request against a real database (`RefreshDatabase`), so the middleware, validation, ORM, and redirect chain are all included.

## Notes on the Go side

Things that are worth writing down, because they are where Laravel for Go differs from what a PHP/Laravel habit expects:

- **Input is typed.** There is no `$request->input('title')`. Each handler declares a struct with `json` tags and calls `r.Validate[T]()`, so a typo in a field name fails at compile time instead of returning `null` at runtime.
- **Validation errors need no plumbing.** `web.Fail(err)` redirects a browser back to the form with errors and old input; Inertia forms read them from `errors`. The same code returns a 422 to API clients.
- **Writes are explicit about their columns.** `model.Update(r, &note, db.Values{"notes": form.Notes})` writes only that column plus `updated_at`. The whole-row variant is `model.Save`, which is a different tool with different failure modes.
- **Route parameters are models.** `model.FromRoute[models.Notes](r, "note")` replaces "parse the ID, query, check for nil, return 404" with one call that already handles all of it.
- **Concurrency comes from the framework, not the handlers.** `net/http` runs each request in its own goroutine, and `queue:work` is a bounded worker pool reading the `jobs` table. A CRUD handler should not spawn goroutines; work that must outlive the request belongs in a job.

## If this grew up

- `notes.user_id` + a policy, so a note belongs to someone. Today every route is open by design — there is no concept of a user here.
- Route names (`notes.destroy`) instead of literal paths in redirects and form actions.
- A `Summarize` job off `Store`, to show the request/worker split (the `jobs` table and the worker process already exist; the pool is just empty).
- A `Show` page for a single note, once a note needs its own URL.

## License

MIT — see [LICENSE.md](LICENSE.md).
