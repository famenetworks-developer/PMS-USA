# Security hardening audit - 06 December 2026

## Implemented in this hardening pass

- JWT parsing is restricted to HS256 and validates the `hotelos` issuer for REST and WebSocket authentication.
- Disabled accounts return the same login error as unknown accounts to reduce account-status enumeration.
- WebSocket connections enforce a 64 KiB read limit, read deadlines, pong refresh handling, write deadlines and accepted message types.
- Security headers now include `Cache-Control: no-store` for application responses; immutable frontend assets retain their explicit cache policy.
- Production configuration rejects the default JWT secret, wildcard/empty CORS, disabled PostgreSQL TLS, default database password and missing JWT expiry configuration.
- Gorilla WebSocket was upgraded to the security-fixed pseudo-version identified by `govulncheck`.
- The frontend lockfile was repaired with `npm audit fix --package-lock-only --omit=dev`; the resulting production dependency audit reported zero vulnerabilities.

## Verification

- `go test ./internal/...`: passed.
- `go build ./...`: passed.
- `npm audit --omit=dev --audit-level=high`: zero vulnerabilities after lockfile remediation.
- `govulncheck ./...`: still reports vulnerabilities in the installed Go 1.26.2 standard library and transitive modules. The Go toolchain must be upgraded to a release containing the listed fixes before production release; this was not silently changed because the installed toolchain is 1.26.2.
- Full integration tests require the isolated PostgreSQL test database and were not claimed as passed when the local database port was unavailable.

## Remaining risks requiring approval or infrastructure evidence

- Multi-hotel tenant isolation is not proven by this pass and needs handler-by-handler resource scoping and negative tests.
- Login throttling is account lockout based; a distributed ingress limiter is still required for horizontally scaled production deployments.
- WebSocket tokens remain query parameters for compatibility; access-log review or a short-lived connection-ticket design is recommended.
- CSP, HSTS, TLS termination, secret storage/rotation, container hardening, image scanning, backups, restore testing, centralized monitoring and alerting require deployment evidence.
- The current repository does not include verified file upload/download workflows; if introduced, they require a separate storage security review.

This document is an evidence record, not a claim of perfect security or ISO/IEC 27001 certification.
