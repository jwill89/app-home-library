# Home Library

A private catalog of the house's books, used from a desktop browser and from a phone, at books.jamescwill.com (and books.mathdad.me).

- Add a book by ISBN (typed, or scanned one after another with the phone's camera), by a title or author search, or by hand. The Library of Congress, Open Library, Google Books, and Hardcover are asked together and their answers merged, field by field, with the source of each kept.
- Covers fetched from those sources, or photographed and cropped on the phone.
- Work, edition, and copy: Dewey and LC numbers, format, dimensions, publisher and date, subjects; new or used, where and when it came from, condition; reading status.
- The Stacks: every book a spine on bookcases drawn on the screen, to browse by category, call number, area, title, or author, and pull a book off its shelf to see its cover and details; and the owner's measured bookcases drawn as a layout fills them.
- Loans, courses, barcode and spine labels, the school documents with their searchable text and citations, and a shelf planner.
- Read-only share links for visitors; passkey sign-in for the one owner.
- Imports from Bookshelf, Goodreads, and LibraryThing; exports as CSV and JSON; nightly backups, with a copy off the host.

See [PLAN.md](PLAN.md) for the decisions, the data model, and the phases, and [docs/ops.md](docs/ops.md) for the droplet.

## Development

```bash
task setup   # frontend dependencies
task db:seed # a new local database with a made-up library in it, and how to sign in
task dev     # Vite on :5173, the server on :8130
task check   # what CI runs: lint, the docs, the tests with their floors, the end-to-end suite, the generated code
```

Go 1.27.5, Node 26, Task, sqlc, PowerShell 7 with PSScriptAnalyzer. A fresh clone runs `git submodule update --init` first, for the shared tooling in `shared/`. Copy `.env.example` to `.env`. The server never makes a database: `task db:seed` makes `devdata/homelibrary.sqlite` and fills it, or an empty file there starts a library with nothing in it, which the server migrates. [AGENTS.md](AGENTS.md) is the guide to working on it, and [shared/standards/README.md](shared/standards/README.md) the standards it follows.
