# BMS

Bus Management System backend API (Go + Gin + GORM/SQLite).

Passengers can browse stops/routes/rides, save favourite stops and routes,
search for a ride by route or by start→destination stops, see live ride
position/next stop/seat availability, and subscribe to an alert when their
ride is a chosen number of stops away from a stop. Admins manage stops,
routes, buses and rides; the driver (admin) side updates a ride's GPS
position, occupancy and next stop, which also drives the alerts. Users who
saved a stop/route that gets edited receive an inbox message.

## Running

```bash
go build -o bms . && ./bms        # or: go run .
```

Environment variables:

| Variable | Default | Purpose |
|---|---|---|
| `PORT` | `8080` | HTTP listen port |
| `DB_PATH` | `bms.db` | SQLite database file |
| `JWTSecret` | insecure dev fallback (warns) | JWT signing secret — set this in production |
| `CORS_ORIGIN` | `*` | Allowed browser origin for the web app (`*` is fine while the API uses Bearer tokens, not cookies) |
| `DISABLE_SWAGGER` | — | Set to any value to disable the Swagger UI/docs routes |
| `SMTP_HOST` / `SMTP_PORT` / `SMTP_USERNAME` / `SMTP_PASSWORD` / `SMTP_FROM` | — / `587` / — / — / `no-reply@bms.local` | Outgoing mail for password-reset OTPs. Without `SMTP_HOST`, codes are printed to the server log (development only) |
| `REDIS_ADDR` / `REDIS_PASSWORD` / `REDIS_DB` | — / — / `0` | Redis for response caching (e.g. `localhost:6379`). When unset or unreachable the API falls back to an in-memory cache |
| `ADMIN_USERNAME` / `ADMIN_PASSWORD` / `ADMIN_EMAIL` / `ADMIN_FULLNAME` | — | Seeds an admin user on startup if one with that username/email doesn't exist (signup only creates regular users) |

## Caching (Redis)

Read-heavy responses are cached: the catalogue (`catalog/stops|routes|buses`,
single route details), ride lists/search results, and single-ride views
(TTLs 5m / 30s / 10s respectively). Every admin mutation to stops, routes,
buses or rides invalidates the affected keys immediately, so reads never
serve stale data after a write — the TTLs are just a safety net. Cache
failures never fail a request; they fall back to the database.

With `REDIS_ADDR` set (e.g. `REDIS_ADDR=localhost:6379`, or
`docker run -p 6379:6379 redis`), go-redis backs the cache and it is shared
across app instances. Without Redis, an equivalent in-memory cache is used
(per-process, lost on restart) — that is also what the test suite runs on.

## Basic flow

```bash
# 1. Admin seeds stops / route / bus / ride (login with the seeded admin first)
curl -X POST localhost:8080/login -d '{"username":"<admin>","password":"<password>"}'

# 2. Passenger signs up, browses the catalogue, finds a ride
curl -X POST localhost:8080/signup -d '{"fullname":"Jane Doe","username":"jane","email":"jane@example.com","password":"secret123"}'
curl localhost:8080/api/user/catalog/routes -H "Authorization: Bearer <token>"
curl "localhost:8080/api/user/find-ride-stop?start_id=<stopId>&stop_id=<stopId>" -H "Authorization: Bearer <token>"

# 3. Passenger subscribes to an arrival alert ("notify me 2 stops before")
curl -X POST localhost:8080/api/user/notify -H "Authorization: Bearer <token>" \
  -d '{"rideid":"<rideId>","stopid":"<stopId>","notify":2}'

# 4. Driver/admin updates the ride position; alerts land in the user inbox
curl -X PUT localhost:8080/api/admin/update-ride -H "Authorization: Bearer <adminToken>" \
  -d '{"rideid":"<rideId>","capacity":12,"longitude":3.35,"latitude":6.35,"nextstopid":"<stopId>"}'
curl localhost:8080/api/user/inbox -H "Authorization: Bearer <token>"
```

## API documentation (Swagger UI)

Interactive docs are generated from the swag annotations on the handlers
(`github.com/swaggo/swag` + `gin-swagger`, the standard Gin setup) and
served by the API itself:

- **UI:** `http://localhost:8080/swagger/index.html` (try-it-out included)
- **Raw spec:** `http://localhost:8080/swagger/doc.json` (also in `docs/swagger.json` / `docs/swagger.yaml`)
- **Auth:** click **Authorize** and enter `Bearer <JWT>` (from `/login` or `/signup`)
- **Disable:** start the server with `DISABLE_SWAGGER=1`

After adding/changing an endpoint, its annotations (`@Summary`, `@Param`,
`@Success`, `@Router`, … above the handler), or a request schema, regenerate
the committed spec in `docs/`:

```bash
go run github.com/swaggo/swag/cmd/swag@latest init -g main.go
```

## API summary

Public: `POST /signup`, `POST /login`, `GET /health`.

Forgot password (email OTP flow): `POST /forgot-password` (emails a 6-digit
code, 10-minute expiry, 5 attempts, 60s resend cooldown) → `POST /verify-reset-otp`
(exchanges the code for a short-lived single-use `reset_token`) →
`POST /reset-password` (sets the new password, min. 8 characters, consumes the token).

User (`Authorization: Bearer <token>` required):

- `GET /api/user/catalog/stops|routes|rides|buses`, `GET /api/user/catalog/route?route_id=`
- `GET /api/user/routes` / `GET /api/user/stops` — saved items; `PUT save-route|save-stop`, `DELETE rem-route|rem-stop`
- `GET /api/user/ride?ride_id=`, `GET /api/user/find-ride-route?route_id=`, `GET /api/user/find-ride-stop?start_id=&stop_id=`
- `POST /api/user/notify` (subscribe), `DELETE /api/user/notify` (cancel)
- `GET /api/user/inbox`, `DELETE /api/user/del-msg`

Admin (admin token required): `POST|PUT|DELETE` under `/api/admin/` for
`create-stop`/`update-stop`/`del-stop`, `create-route`/`update-route`/`del-route`,
`create-bus`/`del-bus`, `create-ride`/`update-ride`, and admin account management:
`POST create-admin` (new admin; rejects duplicate username/email and short
passwords) and `DELETE del-admin` (`{userid}`; cannot delete yourself, a
non-admin, or the last remaining admin).

## Clients (same repo)

- **`web/`** — React + Vite + TypeScript passenger app with a Leaflet live-tracking
  map and an admin panel (create stops/buses/routes/rides, driver ride updates).
  ```bash
  cd web && npm install && npm run dev   # http://localhost:5173
  ```
  Configure the API location with `web/.env` (`VITE_API_BASE_URL`, see `web/.env.example`).
- **`mobile/`** — Expo (React Native) passenger app: catalogue, ride search,
  live ride polling, arrival alerts, saved items and inbox. Admin/driver
  operations are done from the web app for now.
  ```bash
  cd mobile && npm install && npx expo start
  ```
  Defaults to `10.0.2.2:8080` on Android emulators and `localhost:8080` elsewhere;
  on a physical phone set `EXPO_PUBLIC_API_BASE_URL=http://<your-lan-ip>:8080`.

## Tests

```bash
go test ./...
```

Integration-style unit tests run against in-memory SQLite (`test/unit/`).
