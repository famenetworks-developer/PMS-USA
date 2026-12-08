# HotelOS PMS

HotelOS is a hotel property management system. Staff use it to manage rooms, reservations, guests, check-in and checkout, housekeeping, restaurant orders, payments, inventory, maintenance, employees, and reports.

Start with [PROJECT_CODE_GUIDE.md](PROJECT_CODE_GUIDE.md) to learn where code lives. The [code improvement report](CODE_IMPROVEMENT_REPORT.md) records the readability work and its verification.

## Technology

| Part | Technology | Purpose |
| --- | --- | --- |
| Frontend | React, TypeScript, Vite | Browser pages and development server |
| UI | Tailwind CSS, Lucide, Recharts | Styles, icons, charts |
| Client data | Axios, TanStack Query | API requests and cached server data |
| Backend | Go, Gin | HTTP routes, validation, business operations |
| Data | PostgreSQL, GORM | Persistent hotel records and transactions |
| Live updates | WebSocket, PostgreSQL notifications | Refresh affected screens after changes |
| Local services | Docker Compose | PostgreSQL and Redis containers |

## Folders

| Path | What to find there |
| --- | --- |
| `frontend/src/pages/` | One folder per screen |
| `frontend/src/components/` | Shared page controls and the application layout |
| `frontend/src/api/` | Shared HTTP client and feature API calls |
| `frontend/src/contexts/` | Login, theme, and live update state |
| `frontend/src/types/` | TypeScript shapes used by pages |
| `backend/cmd/api/main.go` | Server startup and all HTTP routes |
| `backend/internal/handlers/` | Request handlers for each feature |
| `backend/internal/models/` | Database record types |
| `backend/internal/database/` | Connection, migrations, bootstrap, seed data |
| `backend/internal/middleware/` | Login, roles, audit, and HTTP protections |
| `backend/internal/config/` | Environment configuration |
| `backend/internal/websocket/` | Live event delivery |
| `backend/tests/` | Database-backed workflow and security tests |
| `ISO27001_PMS_Documentation/` | Detailed architecture and security evidence |

## Install and run locally

Install Go and Node.js versions compatible with `backend/go.mod` and `frontend/package.json`, plus Docker Desktop for the local database. From the repository root:

```powershell
docker compose up -d
Copy-Item backend/.env.example backend/.env
cd backend
go mod download
go run ./cmd/api
```

In a second terminal:

```powershell
cd frontend
npm ci
npm run dev
```

Open the URL printed by Vite. The frontend development server proxies `/api`, `/health`, and `/ws` to the Go server on port `8095`; see `frontend/vite.config.ts`. The local PostgreSQL container maps host port `5435` to container port `5432`.

The sample environment file contains example values only. Set your own database password, JWT secret, CORS origin, and bootstrap credentials for your environment. Keep `.env` out of Git. `backend/internal/config/config.go` reads the variables; `backend/.env.example` lists them. In production, set `APP_ENV=production`, `SEED_DEMO_DATA=false`, TLS for PostgreSQL, and the required bootstrap values. `ValidateProduction` rejects unsafe production settings.

| Variable group | What it controls |
| --- | --- |
| `APP_ENV`, `PORT` | Runtime mode and backend port |
| `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_SSLMODE` | PostgreSQL connection |
| `JWT_SECRET`, `JWT_EXPIRES_IN` | Login token signing and lifetime |
| `CORS_ORIGIN`, `FRONTEND_DIST_DIR` | Allowed browser origin and optional built frontend location |
| `SEED_DEMO_DATA` | Development sample records |
| `BOOTSTRAP_*` | First production hotel and administrator |
| `MANAGER_*` | Optional manager account provisioning |
| `NOTION_API_KEY` | Optional server-side Notion export token |

The frontend uses the same-origin `/api/v1` and `/ws` paths by default. `VITE_API_URL` and `VITE_WS_URL` are optional frontend overrides; never put secrets in a `VITE_` variable.

Redis is started by the local Compose file. Check `backend/internal/websocket/hub.go` before changing event delivery. The database connection and schema setup are in `backend/internal/database/database.go`; the server runs migration on startup. Do not point a local development server at production data.

## How requests work

`frontend/src/App.tsx` maps URLs to pages. A page calls a function in `frontend/src/api/endpoints.ts`. The Axios client in `frontend/src/api/client.ts` adds the login token. Gin routes in `backend/cmd/api/main.go` apply authentication and role middleware, then call a feature handler. Handlers read and write GORM models through PostgreSQL. Some successful changes broadcast WebSocket events; `SocketContext.tsx` refreshes the matching cached queries.

Most API paths begin with `/api/v1`. For example:

| Method and path | Purpose | Request / response summary |
| --- | --- | --- |
| `POST /auth/login` | Sign in | Username and password; returns token and user |
| `GET /auth/me` | Check saved login | Returns current user |
| `GET /dashboard/stats` | Dashboard data | Returns metrics and lists |
| `GET /rooms` | List rooms | Returns `rooms` |
| `POST /rooms` | Create room | Room fields; returns `room` |
| `GET /reservations` | List bookings | Returns `reservations` |
| `POST /reservations` | Create booking | Guest, room, dates; returns reservation and message |
| `POST /frontdesk/check-in` | Check in | Reservation ID and optional details |
| `POST /frontdesk/check-out` | Check out | Reservation ID and payment choice |
| `GET /guests` | Find guests | Returns `guests` |
| `GET /housekeeping/tasks` | List tasks | Returns `tasks` |
| `GET /restaurant/orders` | List orders | Returns `orders` |
| `POST /billing/payments` | Record payment | Payment details; returns payment |
| `GET /inventory/items` | List stock | Returns `items` |
| `GET /reports/daily-business` | Daily report | Date query; returns `report` |

The exact fields and role rules are defined by the request structs in `backend/internal/handlers/` and the route registrations in `backend/cmd/api/main.go`. Do not infer permission from the frontend menu: the backend enforces it. The optional [Notion export](docs/NOTION_INTEGRATION.md) has separate setup instructions.

For example, `POST /api/v1/auth/login` accepts `{"username":"your-user","password":"your-password"}` and returns a JSON object with `token` and `user`. Authenticated calls send `Authorization: Bearer <token>`. `POST /api/v1/reservations` accepts fields such as `room_type_id`, `check_in_date`, `check_out_date`, `adults`, and guest details; its success response contains `reservation` and `message`. Use `CreateReservationRequest` in `backend/internal/handlers/reservations.go` for the complete contract and validation.

## Common changes

- **Text on one page:** find the route in `App.tsx`, then edit the matching file under `frontend/src/pages/`.
- **Shared control:** edit its component under `frontend/src/components/common/`; check all pages that import it.
- **New page:** follow an existing page folder, register the route in `App.tsx`, and add a menu entry in `components/layout/Sidebar.tsx` if users should navigate to it.
- **API call:** locate the frontend function in `api/endpoints.ts`, its route in `backend/cmd/api/main.go`, and the handler with the same feature name. Keep the request and response contract compatible.
- **Business rule:** read the whole handler and its database transaction before editing; reservation, front desk, and billing writes affect several records.

## Tests and troubleshooting

```powershell
cd frontend
npm run build
npm run lint
cd ../backend
go test ./internal/... ./cmd/...
go test ./...
```

`go test ./...` includes `backend/tests/` and needs local PostgreSQL running on the configured port. A connection refused error usually means Docker Desktop or the `postgres` container is not running. If the frontend cannot reach the API, check the backend terminal and Vite proxy settings. If login fails after creating a new database, check bootstrap values and whether demo seeding is enabled for that environment. If live updates do not appear, check the `/ws` connection and the server log. Lint currently reports existing warnings; see the improvement report.
