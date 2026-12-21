# ManaTomb

ManaTomb is a hobby web application for *Magic: The Gathering* players.
Search cards from a local Scryfall-powered database, build decks across formats, publish public deck pages, and explore gameplay tools as the project evolves.

This project also serves as a full‑stack learning environment focused on **Go**, **PostgreSQL**, **TailwindCSS**, and maintainable backend architecture.

Read the [product walkthrough](docs/product-walkthrough.md) to follow a deck from a guest draft through playtesting, account saving, and publication.

The [v2 Commander CPU playtesting roadmap](docs/v2/README.md) documents the next
release's scope, Forge feasibility gates, task status, and agent workflow.

> ManaTomb is a non-commercial project. All card data and images are provided by Scryfall.

---

## Features

- Card search with local canonical card data and print-version browsing
- Commander search plus local deck creation for other MTG formats
- Deck builder with saved decks, guest decks, maybeboard support, and import flows
- Signed-in decks save to the account when the editor opens. Card edits save
  immediately; names, notes, tags, and format autosave with local recovery and
  connection retries. Save Deck submits any pending metadata immediately.
- Public deck publishing, browse, detail pages, and fork-to-account flow
- Deck analytics with format-aware validation warnings
- Goldfish playtest with mulligans, drag/drop zones, coin flip, dice roll, and token creation
- User accounts, session-based authentication, and account settings
- Dockerized Go backend with PostgreSQL persistence

---

## Tech Stack

- **Backend:** Go (net/http, html/template), modular monolith  
- **Database:** PostgreSQL  
- **Frontend:** Go templates + TailwindCSS  
- **Data Source:** Scryfall API  
- **Deployment:** Docker, DigitalOcean App Platform  

---

## Running Locally

### 1. Clone the repository

```
bash
git clone https://github.com/zeusborrego/manatomb-v3.git
cd manatomb-v3
```

### 2. Create a `.env` file

```
cp .env.example .env
```

Example values:

```env
DATABASE_URL=postgres://username:password@localhost:5432/manatomb?sslmode=disable
SESSION_COOKIE_SECURE=false
PUBLIC_BASE_URL=http://localhost:8080
SMTP_HOST=
SMTP_PORT=587
SMTP_USERNAME=
SMTP_PASSWORD=
SMTP_FROM=
TRUSTED_PROXY_HOPS=0
CARD_SYNC_ENABLED=true
CARD_SYNC_ON_START=false
CARD_SYNC_MAX_ROWS=0
PORT=8080
```

### 3. Start PostgreSQL (example using Docker)

```
docker run --name manatomb-db \
  -e POSTGRES_USER=postgres \
  -e POSTGRES_PASSWORD=password \
  -e POSTGRES_DB=manatomb \
  -p 5432:5432 \
  -d postgres:15
```

### 4. Run the server

Build the local Tailwind stylesheet whenever templates or JavaScript add or
remove utility classes:

```
npm install
npm run build:css
```

For active frontend development, `npm run watch:css` rebuilds it as files
change. The generated stylesheet is committed and embedded in the Go binary,
so production does not need Node.js or a browser-side Tailwind compiler.

When adding another set to Pack Crack from an official Wizards product
article, follow the source-to-recipe contract in
[the Pack Crack recipe guide](docs/crack-a-pack-recipes.md). It documents
the supported extension points, probability rules, publication gate, and
required database preflight.

Site colors are driven by a small set of centralized palette primitives. See
[the theme system guide](docs/theme-system.md) before changing an existing
palette or adding another signed-in appearance option.

Public release notes live at `/changelog`. Follow
[the release guide](docs/releases.md) when adding a feature or patch version
so the page and shared footer stay in sync.

Then start the server:

```
go run ./cmd/server
```

The app reads `.env` automatically when you run it from the repo root.

CPU Commander play also needs the local Forge service and its three `.env`
settings. Follow [the Forge development setup](services/forge/README.md#using-the-usual-go-run-cmdserver-workflow)
to keep using this command, your existing local database, and port 8080.
CPU play is disabled by default; changing `.env` requires restarting the server.

To force a full Scryfall bulk sync immediately on startup:

```
go run ./cmd/server --sync-now
```

Sync behavior:

- The app schedules a bulk sync every 24 hours from process start.
- The app also runs an immediate startup sync automatically when local card data is missing or on an older app data version.
- You can force an immediate startup sync with `--sync-now` or `CARD_SYNC_ON_START=true`.
- `CARD_SYNC_MAX_ROWS` is a non-destructive development aid. Limited syncs upsert sampled cards without deleting the rest of the local card database. Leave it at `0` in production.
- Oracle role tags refresh from Scryfall's Oracle Tags bulk dataset on startup and daily while `CARD_SYNC_ENABLED=true`. Descendant tags inherit their broad roles; failed refreshes preserve the last good snapshot. Text classification remains the fallback for cards without mapped tags.
- Card role grouping and Analysis use the same resolved roles. A card's action menu lets a player override its primary role for that deck or return to Automatic.
- Deck cost uses the selected printings' known USD prices for the main deck, commander, and sideboard; the maybeboard is excluded and unpriced copies are reported. Use cheapest printings is an explicit version change; ties and cards with no priced paper alternative remain unchanged.
- Printing records stream through a temporary file into PostgreSQL rather than retaining the entire printing catalog in web-service memory. The service needs writable temporary disk space; failed downloads or imports leave the previous catalog intact.
- To recover a web service that becomes unavailable during a sync, temporarily set `CARD_SYNC_ENABLED=false` and redeploy the web component. This preserves existing cards and decks, but pauses card updates. After deploying the streaming importer, restore `CARD_SYNC_ENABLED=true` and verify the logs reach `cards bulk sync complete`.

Navigate to:

```
http://localhost:8080
```

---

## Running with Docker

```
docker build -t manatomb .
docker run -p 8080:8080 --env-file .env manatomb
```

---

## Deployment Overview

ManaTomb is deployed on DigitalOcean App Platform.

- Environment variables configure the app.
- Backend connects to a managed PostgreSQL instance.  
- The server ensures required database tables exist on startup.  
- Deployments are triggered from changes to the `main` branch.
- Health checks can target `GET /healthz`.

Sensitive credentials and connection strings should be kept outside this repository.

### Performance logs

Server timing logs are enabled by default and written to the same stdout/stderr
stream as existing application logs, visible in DigitalOcean runtime logs. Search
for `perf `, `"event":"slow_query"`, or `"slow":true`.

- `PERF_LOG_ENABLED=false` disables timing instrumentation and logs.
- `PERF_SLOW_QUERY_MS=100` sets the slow database operation threshold in milliseconds.
- `PERF_SLOW_REQUEST_MS=500` sets the slow request threshold in milliseconds.

Each dynamic request produces a JSON `request` event with its registered route,
method, status, response bytes, total `duration_ms`, `db_queries`, and summed
`db_ms`. `top_queries` lists the five query call sites with the highest cumulative
database time, including their source file/line, query fingerprint, and count.
`stages_ms` includes template rendering (`render.<template>`) and saved deck
workspace loading (`deck_workspace`). Healthy fast `/healthz` and `/assets/`
requests are omitted; slow or failing ones are logged.

Slow database operations also emit a `slow_query` event with a `source` file/line
and `query_id`. Match `request_id` to the request summary or the response's
`X-Request-ID` header. Background database work has an empty request ID.
SQL text, parameters, query strings, cookies, and request bodies are omitted from
these timing events.

To diagnose a slow page, compare `duration_ms` with `db_ms`, then inspect
`top_queries` and `stages_ms`. Database timings cover driver execution and fetching
rows, excluding application time between row reads and connection pool acquisition.
Preparations and transaction begin/commit/rollback are counted as database
operations; bulk COPY streams are aggregated as one operation. Stage times can overlap database time and each other; do not add
them together. Parallel database work can also exceed total request wall time.
`db_pool_in_use` and `db_pool_open` are snapshots; `db_pool_wait_count_total` and
`db_pool_wait_ms_total` are cumulative process-wide pool-wait counters, useful when
delays increase under concurrent traffic. These are server timings; browser
rendering, image downloads, and network transit require browser measurements.

### Production Release Checklist

- Take and verify a PostgreSQL backup before deploying schema or card-sync changes.
- Before the first v1.0 deploy, confirm there are no case-only duplicate account emails with `SELECT lower(email), count(*) FROM users GROUP BY lower(email) HAVING count(*) > 1;`; resolve any rows returned before startup creates the case-insensitive unique index.
- Set `SESSION_COOKIE_SECURE=true` (this is enabled automatically when `PUBLIC_BASE_URL` uses HTTPS).
- Set `PUBLIC_BASE_URL` to the canonical HTTPS origin, such as `https://manatomb.app`.
- Use the managed PostgreSQL TLS connection string in `DATABASE_URL` (`sslmode=require` or stricter); never carry the local `sslmode=disable` example into production.
- Confirm `GET /robots.txt` and `GET /sitemap.xml` use that same origin, and verify a public card and public deck URL in a social-preview debugger after deployment.
- Configure `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, and `SMTP_FROM` so password reset email can be delivered.
- Use an SMTP submission endpoint that supports STARTTLS; `SMTP_FROM` may be a plain address or a display-name address.
- Set `TRUSTED_PROXY_HOPS` to the number of trusted reverse proxies in front of the app so per-IP rate limits cannot be spoofed. Leave it at `0` when running directly; a direct DigitalOcean App Platform ingress is typically `1`.
- Keep `CARD_SYNC_MAX_ROWS=0` in production and confirm a full sync completes successfully.
- Confirm `GET /healthz` returns 200 with the production database available; the endpoint now reports 503 when database readiness fails.
- Confirm login, password reset delivery, signed-out daily games, signed-out pack generation, signed-in game awards, favorite toggling, profile customization, and one saved-deck edit after deployment.
- Run `npm ci && npm run build:css`, `go test -race ./...`, `go vet ./...`, and `docker build .` before promoting a release. The included CI workflow also enforces generated CSS, tests, vet, and the server build on pull requests.

To test password reset locally, run a local SMTP inbox such as Mailpit, set `SMTP_HOST=localhost`, `SMTP_PORT=1025`, and `SMTP_FROM=noreply@manatomb.local`, then request a reset and inspect the inbox at Mailpit's web UI.

---

## Scryfall Attribution

ManaTomb uses the Scryfall API for card data and images.

- Scryfall API: https://scryfall.com/docs/api  
- Card data © Scryfall  
- Card images © Wizards of the Coast  
- Required: project must remain free and non-commercial  

---

## Contributions

This is a personal learning project, but feedback and suggestions are welcome.
