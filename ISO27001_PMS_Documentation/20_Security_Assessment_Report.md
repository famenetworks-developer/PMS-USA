# PMS assessment working record

Document ID: PMS-ASSESS-001 | Version: 0.1 | Date: 2026-12-03
Prepared by: Software Development Team
Reviewed by: Technical Lead - Pending Review
Approval: Pending Approval
Scope: Current repository. Purpose: record verified findings and assessment limitations.

## Verified findings and evidence

| Severity | Finding | Evidence | Status |
|---|---|---|---|
| High | Administrative PIN reset changes hash without updating password_changed_at, so REST timestamp-based revocation does not cover that reset | backend/internal/handlers/users.go, UpdateUser; backend/internal/middleware/auth.go, AuthMiddleware | Source verified; exploit testing not performed |
| High | WebSocket JWT check does not reload active user or check credential-change timestamp | backend/internal/websocket/hub.go, ServeWS | Source verified; impact depends on event payload/access requirements |
| Medium | Browser permits only four digits while change-password endpoint requires at least 12 characters | frontend/src/pages/login/LoginPage.tsx; backend/internal/handlers/auth.go, ChangePassword | Source verified; policy decision needed |
| Medium | Integration router loads ordinary configuration, migrates and seeds the connected database; selected routes omit production role middleware | backend/tests/api_test.go, setupTestRouter | Source verified; isolated tests required before rerun |
| Medium | WebSocket token passed in URL query; potential access-log disclosure requires logging-path review | backend/internal/websocket/hub.go, ServeWS | Token transport verified; actual log exposure not yet verified |

## Existing controls inventory

LoginHandler uses bcrypt, parameterized username/email lookup, failed-attempt tracking and a 15-minute lock after five failures. Earlier reporting understated this protection. Account lockout does not establish request-level throttling.

REST middleware validates JWTs, loads the current active user, checks password-change timestamps and enforces roles. Super Admin and Hotel Manager have a centralized override; business approval of this policy remains necessary.

WebSocket origin is explicitly checked in ServeWS before upgrade. The permissive upgrader callback alone is not evidence that origin checks are absent. Broadcast routing and payload permissions need further assessment.

Redis is present in configuration, but active application caching has not been established. The real-time implementation uses PostgreSQL LISTEN/NOTIFY; the previous report should not imply Redis drives live events.

## Baseline and safety record

Git status shows pre-existing backend/go.mod and backend/go.sum changes, plus output/ and tmp/. These are preserved.

Historical results from the preceding turn: frontend build passed; handler tests passed; integration suite failed on unavailable Deluxe King inventory. These results have not been rerun in this stage. The earlier test invocation ran migrations and seed logic against configured local storage: describing that invocation as entirely read-only was inaccurate. No cleanup or data rollback has been attempted.

## Remaining assessment work

Complete handler-by-handler authorization and data-flow review, database constraints, upload/OCR behavior, frontend rendering/storage, dependency audit, production configuration and logging review. No full-audit claim or exact inspected-file count is made. Infrastructure secret management, backups, release approvals and organizational controls require external evidence.

Stage 1 remains in progress. Stage 2 proposal is saved separately. Stages 3-7 are pending approval and subsequent implementation/testing. No application source changed in this stage.
