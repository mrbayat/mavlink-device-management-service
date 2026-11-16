# Integration tests (Node.js)

End-to-end black-box tests against a **running** mavlink-device-management-service over HTTP (cookie auth). They do **not** start or stop Postgres/Redis/Kafka/the app.

## Prerequisites

- Node.js ≥ 22
- Management service listening (default `http://127.0.0.1:8080`)
- Migrations applied (`migrate up`), including superadmin seed with a known `SUPERADMIN_PASSWORD`
- Optional: Postgres URL matching the service for hard-delete cleanup and `(DB)` asserts

## Setup

```bash
cd tests/integration
npm install
cp .env.example .env
# set TEST_PASSWORD to the same value as SUPERADMIN_PASSWORD used at migrate
```

## Run

From this directory:

```bash
npm test                     # all suites, concurrency 4
npm run test:migrations
npm run test:health
npm run test:auth
npm run test:drone
npm run test:dm-link
npm run test:gcs-controller
npm run test:connection
npm run test:user
npm run test:socket
npm run test:cert
npm run test:software-package
npm run test:system-settings
npm run test:policy
```

Socket suites require `socket.enabled=true` on the running service (local/develop configs). They cover cookie handshake, heartbeat ack, and Postgres `online` / `last_activity_at` mirroring across connect / multi-tab disconnect.

From the repo root:

```bash
make test-integration
```

Env is loaded with `node --env-file-if-exists=.env` (no dotenv).

| Variable | Default | Purpose |
|---|---|---|
| `BASE_URL` | `http://127.0.0.1:8080` | Service under test |
| `TEST_USERNAME` | `superadmin` | Login username |
| `TEST_PASSWORD` | *(required)* | Same as `SUPERADMIN_PASSWORD` at migrate |
| `TEST_DATABASE_URL` | empty | Enables `(DB)` tests and hard-delete cleanup |
| `HTTP_TIMEOUT_MS` | `15000` | Per-request timeout |
| `EXPECTED_DEFAULT_LIMIT` | `50` | Must equal `list.default_limit` |
| `EXPECTED_MAX_LIMIT` | `100` | Must equal `list.max_limit` |
| `ACCESS_COOKIE_NAME` | `management_access` | Access cookie name |
| `REFRESH_COOKIE_NAME` | `management_refresh` | Refresh cookie name |

## Layout

| Path | Purpose |
|---|---|
| `src/config.js` | Env parsing |
| `src/http-client.js` | `fetch` + cookie jar + JSON/multipart helpers |
| `src/http-errors.js` | `expectHttpError({ status })` (empty bodies by default) |
| `src/auth.js` | Lazy `ensureSession()` / login / logout / change-password |
| `src/db.js` | Optional `pg` pool, hard-delete helpers, `requireDb(t)` |
| `src/fixtures.js` | `uniqueToken()`, `missingId()`, UUID/RFC3339/fingerprint regexes |
| `src/*-client.js` | Per-resource HTTP clients |
| `src/*-fixtures.js` | Per-test scopes with tokenized names and `t.after` cleanup |
| `tests/*.test.js` | One file per surface (`node:test`) |

## Adding a suite

1. Add or extend a `*-client.js` for the HTTP surface.
2. Add a `*-fixtures.js` scope that tracks ids and cleans up (prefer `TEST_DATABASE_URL` hard-delete when set).
3. Add `tests/<resource>-<action>.test.js` using `node:assert/strict`.
4. Wire an npm script filter if useful.

Do not log cookie or JWT values. Do not assert Kafka consumer delivery for policy publish — HTTP publish + publications API is enough.
