# Ticket Sales and Event Booking System

Monorepo for the Brothers IT PLC assessment: a Go (Gin) API with PostgreSQL and a React + TypeScript frontend.
Organizers publish events and sell tickets online or at a point of sale, attendees book and pay (simulated),
scanners check tickets in at the gate, and administrators approve organizers and payouts.

```
backend/    Go API (clean layers: domain, application, infrastructure, delivery)
frontend/   React, TypeScript (strict), Tailwind, TanStack Query
render.yaml Render blueprint
```

## Quick start (Docker only)

Requires Docker with Compose.

```bash
git clone <repository-url> && cd <repository>
cp .env.example .env
docker compose up --build -d
docker compose exec backend seed
```

| What | URL |
| --- | --- |
| Frontend | http://localhost:3000 |
| API | http://localhost:8080/api/ |
| API docs (Swagger UI) | http://localhost:8080/api/docs/ |
| Health | http://localhost:8080/api/health/ |

The frontend container proxies `/api` to the backend, so the app works from a single origin.
`docker compose down` stops everything; the `pgdata` volume keeps the database (`docker compose down -v` wipes it).

### Environment variables (`.env`)

| Variable | Purpose |
| --- | --- |
| `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB` | Database credentials used by Postgres and the API |
| `JWT_SECRET` | HMAC secret for signing access tokens; use a long random value outside local development |

The backend itself reads `DATABASE_URL` and `JWT_SECRET` (required) and `PORT` (default `8080`); compose builds `DATABASE_URL` from the variables above.

### Migrations

SQL migrations live in `backend/infrastructure/migrations` and are embedded in the binary.
The API applies pending migrations on startup, so there is no separate step. They are forward-only.

### Create an administrator

Administrators cannot self-register. Create one with:

```bash
docker compose exec backend createadmin -email admin@yourcompany.com -password 'a-strong-password' -name 'Admin'
# or: make admin EMAIL=admin@yourcompany.com PASSWORD='a-strong-password'
```

### Load sample data

```bash
docker compose exec backend seed
```

The seed drives the real API in-process, so every row is created through the same rules as production traffic.
It is idempotent: it does nothing if events already exist. It creates an administrator, organizers (one approved,
one pending), attendees, POS and scanner accounts, four events (one draft), ticket types, bookings in several states,
a POS sale, a check-in and payouts in different states.

### Run the tests

```bash
make test
# or
docker compose run --rm backend-tests
docker compose run --rm frontend-tests
```

Backend tests are integration tests against a throwaway PostgreSQL database, including concurrency cases
(overselling, double payment settlement, double check-in, concurrent payout requests and approvals).
Frontend tests use Vitest and React Testing Library against a mocked `fetch`.

## Test credentials

Created by `seed`. All passwords are `Password123!`.

| Role | Email | Notes |
| --- | --- | --- |
| Administrator | `admin@example.com` | Approves organizers and payouts, sets the platform fee |
| Organizer | `olive@example.com` | Approved; owns the demo events, ticket types, staff and payouts |
| Organizer (pending) | `pending@example.com` | Cannot sign in until an administrator approves the account |
| Attendee | `ann@example.com`, `bob@example.com` | Book and pay, view tickets |
| POS | `pos@example.com` | Assigned to the demo events |
| Scanner | `scanner@example.com` | Assigned to the demo events |

## Architecture

The backend follows the layering below; dependencies point inwards.

- `domain` — entities, rules and repository interfaces; no framework imports.
- `application` — use cases per area (auth, events, bookings, finance, payouts, and so on).
- `infrastructure` — PostgreSQL repositories (pgx, plain SQL), migrations, JWT and bcrypt, QR generation.
- `delivery` — Gin router, handlers, DTOs, auth and role middleware, error mapping.
- `shared` — typed errors, pagination, code generation. `app` wires everything for `cmd/api`, `cmd/seed` and the tests.

Authorization is enforced twice: role middleware per route, then ownership checks in the services
(an organizer only touches their events, staff only their assigned events, attendees only their bookings).
Resources belonging to other users answer `404`; forbidden actions on visible resources answer `403`.

The frontend is organized by feature (`src/features/*`) over a small typed API client (`src/lib/api.ts`).
Every list and form has loading, empty, error and success states.

### Business rules worth knowing

- **Inventory** is reserved with one atomic `UPDATE … WHERE sold_quantity + n <= total_quantity`, with rows locked in a
  stable order, so concurrent buyers can never oversell. Cancelling a pending booking releases its stock.
- **Payments** are simulated. Settlement is a conditional update on `status = 'pending'`, so a payment is processed
  exactly once. Success confirms the booking and issues its tickets in the same transaction; failure cancels the booking
  and releases the reserved stock.
- **Tickets** carry a secret code (the only thing encoded in the QR). Check-in is a single statement that flips
  `valid → used` and records the scan, so a ticket can only be admitted once, even under concurrent scans.
- **Money** is stored as integer cents everywhere. The platform fee is a percentage in basis points (default 5%),
  applied to each sale and stored on the ledger so later fee changes never rewrite history.
- **Payouts** are limited by the available balance (net earnings minus paid out minus pending requests). Requests lock the
  organizer row, and approval is applied exactly once and debits the ledger in the same transaction.

## Database design

PostgreSQL, UUID primary keys, `CHECK` constraints for quantities and amounts, foreign keys throughout.

```
users ──< organizer_profiles (1:1 for organizers)
users ──< events                       (organizer owns events)
events ──< ticket_types                (unique name per event, case-insensitive)
users ──< bookings ──< booking_items >── ticket_types
bookings ──< payments                  (one active payment per booking: partial unique index)
bookings ──< tickets ──1 ticket_check_ins   (UNIQUE ticket_id: one admission per ticket)
users ──< staff_accounts               (organizer who created a POS/scanner user)
event_staff                            (staff user ↔ event assignments)
users ──< payout_accounts, payout_requests
financial_transactions                 (signed ledger: sale +, platform_fee −, payout −)
platform_settings                      (single row: fee in basis points)
```

Why it is shaped this way:

- **One signed ledger** (`financial_transactions`) instead of stored balances: balances are `SUM`s, so they cannot drift.
  Unique indexes on `(booking_id, type)` and on the payout request make ledger writes idempotent.
- **`booking_items` snapshot the unit price** at purchase time, so later price edits do not change past bookings.
- **Online and POS sales share `bookings`** (a `channel` column plus `sold_by` for POS), so tickets, ledger and reports
  have a single code path.
- **Constraints carry the invariants** that matter under concurrency (inventory `CHECK`, single active payment, single
  check-in, single ledger row per booking), not only application code.

## API

Full reference with schemas in Swagger UI at `/api/docs/` (source: `backend/docs/openapi.yaml`).
All endpoints except `health`, `auth/register`, `auth/register-organizer` and `auth/login` require
`Authorization: Bearer <token>`. Errors share one shape: `{"error": {"code": "...", "message": "..."}}`.
List endpoints accept `page` and `page_size` (default 20, max 100).

- **Rate limiting:** in-memory, per client IP: 300 requests per minute overall and 10 per minute on login and registration.
  Excess requests get `429` with a `Retry-After` header. `X-Forwarded-For` is trusted only from private network ranges
  (the bundled nginx). The limiter is per API instance, so scaling out would need a shared store. Behind Render's public proxy
  chain every visitor shares one bucket, so the login limit is global on that deployment.
- **CSV export:** `GET /api/organizer/transactions/export/` (organizer ledger) and `GET /api/admin/balances/export/`
  (all organizers). Both are also available as "Export CSV" buttons on the Finance pages. Text cells that could be read
  as spreadsheet formulas are escaped.

## Deployment

**Render (included).** `render.yaml` defines the database, the API and the frontend. In Render choose
*New → Blueprint*, point it at this repository and apply. `JWT_SECRET` is generated and `DATABASE_URL` is wired automatically.
Once the API is live, set `BACKEND_URL` on the frontend to the API's public URL (for example
`https://ticketing-backend-xxxx.onrender.com`) and redeploy it; free services cannot be reached over Render's private network.
To load demo data or an administrator into the hosted database,
run the commands from your machine against the database's *external* connection string:

```bash
docker compose run --rm --no-deps -e DATABASE_URL='<external-connection-string>' -e JWT_SECRET=x backend seed
```

**Railway.** Create a Postgres plugin and two services from the `backend` and `frontend` directories (each has a Dockerfile).
Set `DATABASE_URL` (reference the plugin) and `JWT_SECRET` on the backend, and `BACKEND_URL=<backend URL>` on the frontend.

**VPS.** Install Docker, clone, create `.env` with a strong `JWT_SECRET`, run `docker compose up -d --build`, and put a TLS
reverse proxy (Caddy or nginx) in front of port 3000.

## Known limitations

- Logout discards the token on the client; tokens are not revoked server-side and expire on their own.
- Pending bookings hold stock until they are paid or cancelled; there is no automatic reservation expiry.
- Payments are simulated; there is no real payment gateway or refund flow.
- Staff accounts cannot be disabled once created.
- Event images are URLs, not uploads.
- Search is a case-insensitive substring match on the title; date filters use UTC dates.
- Migrations are forward-only (no down scripts).
- Rate limiting is in-memory and per instance; CSV export covers the two financial reports only.
- Not implemented: email notifications.
