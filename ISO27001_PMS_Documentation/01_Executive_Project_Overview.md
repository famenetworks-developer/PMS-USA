# PMS security assessment - executive overview

Document ID: PMS-OV-001 | Version: 0.1 | Date: 2026-12-03

PMS is a HotelOS property-management application covering dashboard reporting, front desk, reservations, rooms, housekeeping, guests, restaurant, finance, inventory, procurement, maintenance, employees, revenue, reports and settings. The inspected implementation uses a React/TypeScript frontend, Go/Gin API, PostgreSQL, JWT authentication, role middleware, WebSocket events and Docker Compose for local services.

The Stage 1 assessment is complete enough to produce an implementation proposal. Source changes are paused pending technical-lead approval as required by the project workflow.

## Current assessment outcome

Existing controls include bcrypt credential checks, failed-login lockout, JWT expiry, active-user checks for REST requests, password-change session invalidation, backend role checks, CORS handling, mutation audit records, transactional database operations and a health endpoint.

The most material code findings are credential-reset session invalidation, WebSocket identity revalidation, the mismatch between four-digit access PINs and the 12-character change-password endpoint, and test isolation. Production secrets, backups, network controls, headers, monitoring and release approval remain evidence requests for the relevant teams.

No ISO/IEC 27001 certification or organization-wide compliance claim is made.
