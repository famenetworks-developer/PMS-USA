# Security implementation change log

Document ID: PMS-CHG-001 | Version: 1.0 | Date: 2026-12-03

| Change | Files | Result |
|---|---|---|
| P01: invalidate sessions after administrator PIN reset; handle bcrypt errors | backend/internal/handlers/users.go | `password_changed_at` is updated whenever a PIN is reset; hashing failure returns a server error |
| P02: revalidate WebSocket identity | backend/internal/websocket/hub.go | WebSocket checks token claims, current user, active status and password-change timestamp before upgrade |
| P02: enforce origin per connection | backend/internal/websocket/hub.go | Removed mutable global upgrader behavior; connection-specific origin validation is used |
| P07: baseline HTTP hardening headers | backend/internal/middleware/auth.go; backend/cmd/api/main.go | Added nosniff, frame denial, referrer policy and permissions policy |
| P06: deterministic integration fixture | backend/tests/api_test.go | Workflow creates a synthetic available room rather than depending on seeded availability |
| Security regression coverage | backend/tests/hardening_test.go; backend/tests/api_test.go | Added PIN reset, same-second JWT, deactivated WebSocket, header, role and workflow verification |

P03 query-token access-log exposure, P04 credential-policy reconciliation and P05 distributed rate limiting remain subject to deployment/policy decisions. No production deployment or production migration was performed.
