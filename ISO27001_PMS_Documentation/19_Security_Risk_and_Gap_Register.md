# PMS security risk and gap register

Document ID: PMS-RISK-001 | Version: 0.1 | Date: 2026-12-03

| ID | Category | Risk / gap | Priority | Evidence | Owner / next action |
|---|---|---|---|---|---|
| R-01 | Credential policy / brute-force risk | The login credential is a four-digit numeric PIN with only 10,000 combinations. The available implementation evidences failed-login lockout after five failures for 15 minutes. No API-gateway, reverse-proxy or infrastructure protection was verified, so lockout is the only brute-force protection evidenced in the reviewed application. | High / top decision | frontend/src/pages/login/LoginPage.tsx; backend/internal/handlers/auth.go; infrastructure evidence not available | Technical lead and management: decide whether PIN policy is acceptable; do not change it automatically |
| R-02 | Authentication | Administrator PIN reset did not update password_changed_at. Existing tokens could remain valid; this is now fixed and tested. | Closed in code; verify review | backend/internal/handlers/users.go; middleware/auth.go; hardening_test.go | Technical lead: review P01 |
| R-03 | WebSocket | Token validity was checked, but current user status and password-change revocation were not rechecked; this is now fixed and tested for inactive users. | Closed in code; follow-up test | backend/internal/websocket/hub.go; hardening_test.go | Technical lead: review P02 |
| R-04 | Testing | Integration tests use configured database state and failed when no Deluxe King room was available. | Medium | backend/tests/api_test.go; observed test output | Technical team: isolate fixtures |
| R-05 | Token exposure | WebSocket token is supplied in a query parameter; access-log behavior needs verification. | Medium | backend/internal/websocket/hub.go | Technical team/operations: review logs and transport |
| R-06 | Infrastructure | Production secret storage, rotation, TLS termination, firewall and segmentation are not repository evidence. | High | backend/.env.example; deployment metadata | Infrastructure team: provide evidence |
| R-07 | Continuity | Backup schedule, retention, restore tests and RPO/RTO are not repository evidence. | High | docker-compose.yml only provides local volume persistence | Infrastructure/management: provide evidence |
| R-08 | API hardening | No dedicated distributed rate-limiter middleware was identified. Baseline security headers are now implemented. Account lockout exists and must be considered separately. | Medium | backend/internal/middleware/auth.go; handlers/auth.go | Technical lead: review P05 after deployment review |
| R-09 | Dependency assurance | Manifests are present, but no independent local vulnerability audit result is recorded. | Medium | backend/go.mod; frontend/package.json | Technical team: run approved local audit |
