# Backend technical documentation

`backend/cmd/api/main.go` starts the service, applies gzip, security headers and CORS, registers the health, WebSocket and `/api/v1` routes. Handlers implement module behavior. `middleware/auth.go` performs JWT, active-user, password-change and role checks.
