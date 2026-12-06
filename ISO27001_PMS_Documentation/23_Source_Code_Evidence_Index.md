# PMS source-code evidence index

Document ID: PMS-EVID-001 | Version: 1.0 | Date: 2026-12-03

| Source | Evidence |
|---|---|
| backend/cmd/api/main.go | Startup, route registration, middleware order, security headers, health and WebSocket endpoints |
| backend/internal/middleware/auth.go | JWT claims and validation, active-user check, whole-second password-change revocation, roles, CORS and audit logging |
| backend/internal/handlers/auth.go | Login, bcrypt comparison, failed-attempt lockout, password change and user response behavior |
| backend/internal/handlers/users.go | Account creation, PIN validation, administrator controls, credential reset timestamp and hashing-error handling |
| backend/internal/websocket/hub.go | WebSocket token parsing, current-user validation, active status, timestamp revocation, origin check and PostgreSQL events |
| backend/internal/models/models.go | User roles, entities, relationships and sensitive data fields |
| backend/internal/database/database.go | PostgreSQL connection and GORM migrations |
| backend/internal/database/seed.go | Development seed credentials and synthetic operational data |
| backend/tests/api_test.go | Integration workflow, login, booking and deterministic synthetic room fixture |
| backend/tests/hardening_test.go | PIN reset invalidation, same-second JWT rejection, deactivated WebSocket rejection, header tests and role tests |
| frontend/src/App.tsx | Route inventory and protected layout |
| frontend/src/api/client.ts | Browser token storage and Authorization header behavior |
| frontend/src/contexts/AuthContext.tsx | Client authentication state |
| frontend/src/contexts/SocketContext.tsx | WebSocket token use and live-query invalidation |
| frontend/src/pages/login/LoginPage.tsx | Four-digit login input behavior |
| docker-compose.yml | Local PostgreSQL and Redis services |
