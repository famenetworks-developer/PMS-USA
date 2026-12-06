# Complete system architecture

The browser calls the Gin API through `/api/v1`, using bearer JWTs. Gin middleware validates identity and roles before handlers use GORM and PostgreSQL. PostgreSQL LISTEN/NOTIFY feeds the WebSocket hub. See `diagrams/overall-system.mmd`, `authentication.mmd`, `authorization.mmd` and `data-flow.mmd`.
