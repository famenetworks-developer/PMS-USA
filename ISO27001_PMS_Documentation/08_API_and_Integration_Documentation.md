# API and integration documentation

`backend/cmd/api/main.go` registers 61 application routes plus health and WebSocket endpoints. Login is public; the remaining API group uses JWT middleware. `RequireRole` protects privileged mutations and sensitive reads. PostgreSQL LISTEN/NOTIFY is used for real-time events. No external production integration was verified.
