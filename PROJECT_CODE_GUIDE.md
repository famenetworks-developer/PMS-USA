# Project code guide

This handbook follows one request through HotelOS and then shows where each feature lives. Read [README.md](README.md) first for installation and commands.

## 1. Start with the two entry points

The browser starts in `frontend/src/main.tsx`. It loads CSS and renders `App.tsx`. `App.tsx` supplies the theme, query cache, login state, socket state, and router. Public `/login` opens `pages/login/LoginPage.tsx`. Other routes pass through `ProtectedRoute` and render inside `components/layout/AppLayout.tsx`.

The Go server starts in `backend/cmd/api/main.go`. It loads `internal/config/config.go`, connects to PostgreSQL, runs migrations and optional bootstrap/seed work, starts the WebSocket hub, and registers routes. The `/health` route is public. Most business routes are under `/api/v1` and use the authentication and audit middleware; role requirements are attached to individual routes.

## 2. Follow a request

1. A page calls a feature function in `frontend/src/api/endpoints.ts`.
2. `frontend/src/api/client.ts` sends the HTTP request and adds the stored token. A 401 clears the saved login and returns to `/login`.
3. The route in `backend/cmd/api/main.go` chooses a handler and any required roles.
4. `backend/internal/middleware/auth.go` checks the token and role.
5. A handler in `backend/internal/handlers/` validates input and uses the shared GORM connection in `backend/internal/database/database.go`.
6. Database record definitions and relationships come from `backend/internal/models/models.go`. `MigrateDB` applies the schema and database constraints at startup.
7. Some handlers call `websocket.BroadcastEvent` after a successful transaction. `frontend/src/contexts/SocketContext.tsx` invalidates matching TanStack Query cache entries, letting screens fetch fresh data.

The frontend API helpers often unwrap a named response field. For example, `roomsApi.getRooms` returns `response.data.rooms ?? []`. If you change a handler response key, locate every frontend consumer first.

## 3. Frontend map

| Location | Responsibility |
| --- | --- |
| `src/App.tsx` | Route list, providers, protected route, lazy page loading |
| `src/pages/login/` | Sign-in form and stored session entry |
| `src/pages/dashboard/` | Summary panels and charts |
| `src/pages/frontdesk/` | Arrivals, check-in, checkout, room transfer |
| `src/pages/calendar/`, `reservations/` | Booking timeline and reservation screens |
| `src/pages/rooms/`, `housekeeping/` | Room status and cleaning tasks |
| `src/pages/guests/` | Guest profiles |
| `src/pages/restaurant/`, `finance/` | Orders, folios, invoices, payments |
| `src/pages/inventory/`, `procurement/` | Stock and purchase orders |
| `src/pages/maintenance/`, `employees/` | Work orders and staff information |
| `src/pages/revenue/`, `reports/`, `settings/` | Financial views, daily report, administrative settings |
| `src/components/layout/` | App shell, navigation, top bar, global search |
| `src/components/common/` | Modal, status badge, header, cards, search/sort controls, error boundary |
| `src/contexts/AuthContext.tsx` | Saved user/token, startup session check, login/logout, role helper |
| `src/contexts/SocketContext.tsx` | WebSocket connection and query refresh |
| `src/contexts/ThemeContext.tsx` | Theme state |
| `src/api/client.ts` | Axios base URL and request/401 interceptors |
| `src/api/endpoints.ts` | Feature API functions and response unwrapping |
| `src/types/index.ts` | Shared page data types |
| `src/index.css`, `src/App.css` | Global presentation rules |

The route list is in `App.tsx`; the sidebar menu is in `components/layout/Sidebar.tsx`. They are separate: adding a page route does not automatically add a menu link. `frontend/vite.config.ts` proxies local API and socket traffic. `frontend/scripts/` contains production smoke and performance checks.

Within `components/common/`, `Modal.tsx` holds dialogs, `PageHeader.tsx` supplies screen headings, `StatCard.tsx` displays metrics, `StatusBadge.tsx` formats statuses, `SearchSortControls.tsx` supplies list controls, and `AppErrorBoundary.tsx` catches render errors. Within `components/layout/`, `Sidebar.tsx` defines navigation groups, `Topbar.tsx` shows page actions, `GlobalSearch.tsx` handles global search, and `AppLayout.tsx` ties the shell together. `pages/dashboard/DashboardCharts.tsx` holds the charts loaded by `DashboardPage.tsx`.

`src/preload.ts` is frontend loading support; `src/index.css` holds the main design styles and `src/App.css` holds additional app styles. `frontend/public/` contains static icons and fonts. `frontend/src/assets/` contains bundled images. `frontend/tsconfig*.json`, `tailwind.config.js`, `postcss.config.js`, and `vite.config.ts` control compilation and styling; the lockfile pins installed npm dependencies.

## 4. Backend map

| Location | Responsibility |
| --- | --- |
| `cmd/api/main.go` | Startup, middleware order, route registration, static frontend serving |
| `internal/config/config.go` | Environment values and production validation |
| `internal/database/database.go` | PostgreSQL connection pool, migration and constraints |
| `internal/database/bootstrap.go` | Initial production hotel/admin creation |
| `internal/database/seed.go` | Development demo data |
| `internal/database/manager.go` | Optional manager provisioning |
| `internal/models/models.go` | GORM models, fields, relationships, status values |
| `internal/middleware/auth.go` | JWT authentication, roles, audit, CORS, security headers |
| `internal/websocket/hub.go` | Client connections, database notifications, broadcast |
| `internal/handlers/auth.go`, `users.go` | Login, account, and staff access |
| `internal/handlers/dashboard.go`, `reports.go` | Dashboard and daily business report |
| `internal/handlers/rooms.go`, `reservations.go` | Room catalog/status and booking lifecycle |
| `internal/handlers/frontdesk.go`, `identity.go` | Arrival/departure operations and NID text parsing |
| `internal/handlers/guests.go`, `housekeeping.go` | Guest records and cleaning tasks |
| `internal/handlers/restaurant.go`, `billing.go` | Restaurant orders, folios, invoices, payments |
| `internal/handlers/inventory.go`, `maintenance.go` | Stock, suppliers, purchase orders, maintenance |
| `internal/handlers/employees.go`, `settings.go` | Staff views, hotel configuration, audit and notifications |
| `internal/handlers/notion.go` | Optional server-side Notion page export |
| `tests/` | Database-backed API and hardening tests |

Each handler file corresponds to a business area. Some files contain several related endpoints. There is no separate service layer: business rules are in the handlers, so read the full handler before moving code.

`backend/internal/handlers/identity_test.go` checks identity parsing and `notion_test.go` checks the Notion request without a real token. `backend/tests/api_test.go` exercises the guest workflow against PostgreSQL; `hardening_test.go` checks security rules. `backend/go.mod` and `go.sum` define and lock Go dependencies.

## 5. Transactions that need special care

`CreateReservation` in `reservations.go` checks dates and guest counts, finds or creates a guest, checks room availability under locks, calculates price and taxes, then saves booking and financial records. The database also has an overlap exclusion constraint. Keep those protections together.

`CheckInGuest`, `CheckOutGuest`, and `TransferRoom` in `frontdesk.go` change reservations, room state, folios, and sometimes housekeeping tasks. They use transactions and broadcast events only after commit. `RecordPayment` and refund handling in `billing.go` update payment, folio, and invoice records together. These functions are long because changing their write order or error handling can change behavior; simplify only with database-backed tests.

`MigrateDB` in `database.go` uses a PostgreSQL advisory lock so two server instances do not migrate the schema at the same time. It creates an extension, runs GORM migrations, and applies additional database constraints. Treat migration edits as schema changes requiring their own review.

## 6. Configuration and deployments

Use `backend/.env.example` to see variable names. Local `.env` is ignored. `config.LoadConfig` reads environment values; `ValidateProduction` checks production settings. `docker-compose.yml` defines local PostgreSQL and Redis. `vercel.json` and the frontend build files are deployment configuration. Optional Notion setup is in `docs/NOTION_INTEGRATION.md`.

For a new environment, check the configured database host/port and CORS origin before debugging code. Do not copy local demo credentials into production or put secrets in `VITE_` variables.

## 7. How to make a safe change

1. Search for the visible text, route path, or API function with `rg`.
2. Start at the page, follow its API helper to the route and handler, then read the relevant model.
3. Check role middleware and all handlers touching the same record.
4. Keep public paths, JSON names, status values, and database columns stable unless a coordinated compatibility change is planned.
5. For a UI text or layout change, inspect all uses of a shared component. For a data rule, inspect transactions and constraints.
6. Run `npm run build`, `npm run lint`, `go test ./internal/... ./cmd/...`, and database-backed `go test ./...` when local PostgreSQL is available.
7. Review the diff for unexpected CSS, routes, migrations, environment defaults, and response changes.

To understand an unfamiliar file, look at its imports, exported functions, request structs, and call sites. In a handler, find every early return and the transaction commit. In a page, find query hooks, mutations, and render sections. The existing ISO documentation provides deeper architecture and security context, but the code remains the source of truth.
