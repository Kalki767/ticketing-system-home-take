# Ticket Sales and Event Booking System

Go (Gin) API with PostgreSQL and a React + TypeScript frontend. Organizers publish events and sell tickets online or at
a point of sale, attendees book and pay (simulated), scanners check tickets in, and administrators approve organizers and payouts.

**Live demo:** https://ticketing-frontend-kjj6.onrender.com (free hosting, the first request can take about a minute).
API docs: `/api/docs/`.

## Run it

Requires Docker with Compose.

```bash
cp .env.example .env
docker compose up --build -d
docker compose exec backend seed
```

- App: http://localhost:3000
- API docs: http://localhost:8080/api/docs/

Migrations run automatically when the API starts. Create an administrator with
`docker compose exec backend createadmin -email you@example.com -password '...' -name 'Admin'`.

## Tests

```bash
make test
```

Backend integration tests run against a throwaway PostgreSQL database and cover overselling, double payment,
double check-in and concurrent payouts. Frontend tests use Vitest and React Testing Library.

## Test accounts

Created by `seed`. Every password is `Password123!`.

| Role | Email |
| --- | --- |
| Administrator | `admin@example.com` |
| Organizer | `olive@example.com` |
| Organizer (pending approval) | `pending@example.com` |
| Attendee | `ann@example.com`, `bob@example.com` |
| POS | `pos@example.com` |
| Scanner | `scanner@example.com` |

## Design

- **Layers:** `domain` (rules and interfaces), `application` (use cases), `infrastructure` (PostgreSQL via pgx and plain SQL,
  JWT, bcrypt), `delivery` (Gin handlers and middleware). The frontend is organized by feature.
- **Authorization** is checked twice: role middleware on each route, then ownership checks in the services.
- **Inventory** is reserved with one atomic `UPDATE` guarded by a `CHECK`, so concurrent buyers cannot oversell.
- **Payments** settle exactly once. A failed payment cancels the booking and releases the stock.
- **Check-in** is a single statement that flips a ticket from `valid` to `used`, so a ticket is admitted once.
- **Money** is integer cents. Balances are sums over one signed ledger table, so they cannot drift.
- **Rate limiting** is in memory per IP: 300 requests a minute, 10 a minute on login and registration.
- **CSV export** is available for the organizer ledger and the admin balances.

## Deploy

`render.yaml` is a Render Blueprint (database, API, frontend). After the API is live, set `BACKEND_URL` on the frontend
to the API's public URL and redeploy it. Locally, `docker compose up` is all you need.

## Known limitations

- Logout only discards the token on the client.
- Pending bookings hold stock until paid or cancelled, with no automatic expiry.
- Payments are simulated and there are no refunds.
- Staff accounts cannot be disabled.
- Event images are URLs, not uploads.
- Rate limiting is per API instance, and on Render every visitor shares one bucket.
- No email notifications.
