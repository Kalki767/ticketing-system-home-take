# Ticket Sales and Event Booking System

Go (Gin) API with PostgreSQL and a React + TypeScript frontend. Organizers publish events and sell tickets online or at
a point of sale, attendees book and pay (simulated), scanners check tickets in, and administrators approve organizers and payouts.

**Live demo:** https://ticketing-frontend-kjj6.onrender.com (free hosting, the first request can take about a minute).

## Setup (Docker only)

1. **Clone**
   ```bash
   git clone https://github.com/Kalki767/ticketing-system-home-take.git && cd ticketing-system-home-take
   ```
2. **Configure environment variables**
   ```bash
   cp .env.example .env
   ```
   | Variable | Purpose |
   | --- | --- |
   | `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB` | Database credentials |
   | `JWT_SECRET` | Secret for signing access tokens; use a long random value outside local development |
3. **Start with Docker Compose**
   ```bash
   docker compose up --build -d
   ```
4. **Migrations** are SQL files in `backend/infrastructure/migrations`, embedded in the API and applied automatically on startup.
5. **Create an administrator**
   ```bash
   docker compose exec backend createadmin -email you@example.com -password 'a-strong-password' -name 'Admin'
   ```
6. **Load sample data** (events, ticket types, users, bookings, payouts)
   ```bash
   docker compose exec backend seed
   ```
7. **Run the tests** (backend integration tests and frontend tests)
   ```bash
   make test
   ```
8. **Open the app**
   - Frontend: http://localhost:3000
   - API docs (Swagger UI): http://localhost:8080/api/docs/

## Test credentials

Created by `seed`. Every password is `Password123!`.

| Role | Email |
| --- | --- |
| Administrator | `admin@example.com` |
| Organizer | `olive@example.com` |
| Organizer (pending approval) | `pending@example.com` |
| Attendee | `ann@example.com`, `bob@example.com` |
| POS | `pos@example.com` |
| Scanner | `scanner@example.com` |

## Architecture

- **Backend layers:** `domain` (rules and repository interfaces), `application` (use cases), `infrastructure`
  (PostgreSQL via pgx and plain SQL, JWT, bcrypt, QR codes), `delivery` (Gin handlers, middleware, DTOs), `shared`
  (errors, pagination). Dependencies point inwards.
- **Authorization** is checked twice: role middleware on each route, then ownership checks in the services.
- **Frontend:** organized by feature, over one small typed API client.

## Database design

PostgreSQL with UUID keys, foreign keys and `CHECK` constraints.

```
users ──< organizer_profiles        (1:1 for organizers)
users ──< events ──< ticket_types   (organizer owns events)
users ──< bookings ──< booking_items >── ticket_types
bookings ──< payments               (one active payment per booking)
bookings ──< tickets ──1 ticket_check_ins   (one admission per ticket)
users ──< staff_accounts, event_staff       (POS and scanner users, assigned to events)
users ──< payout_accounts, payout_requests
financial_transactions              (signed ledger: sale +, platform_fee −, payout −)
platform_settings                   (fee in basis points)
```

- **One signed ledger** instead of stored balances: balances are sums, so they cannot drift. Money is integer cents.
- **Inventory** is reserved with one atomic `UPDATE` guarded by a `CHECK`, so concurrent buyers cannot oversell.
- **Payments** settle exactly once, and a failed payment cancels the booking and releases the stock.
- **Check-in** is a single statement that flips a ticket from `valid` to `used`, so a ticket is admitted once.
- **Online and POS sales** share the `bookings` table (a `channel` column), so tickets and the ledger have one code path.
- **`booking_items` snapshot the unit price**, so later price edits do not change past bookings.

## Extras

Rate limiting (in memory, per IP: 300 requests a minute, 10 a minute on login and registration) and CSV export of the
organizer ledger and admin balances.

## Deploy

`render.yaml` is a Render Blueprint (database, API, frontend). After the API is live, set `BACKEND_URL` on the frontend
to the API's public URL and redeploy it.

## Known limitations

- Logout only discards the token on the client.
- Pending bookings hold stock until paid or cancelled, with no automatic expiry.
- Payments are simulated and there are no refunds.
- Staff accounts cannot be disabled.
- Event images are URLs, not uploads.
- Rate limiting is per API instance, and on Render every visitor shares one bucket.
- No email notifications.
