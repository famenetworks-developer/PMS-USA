# Deployment and configuration management

Local commands are `docker compose up -d`, `go run ./cmd/api` from `backend/`, and `npm run dev` from `frontend/`. `npm run build` creates the frontend bundle. Production deployment was not performed. Production configuration must use unique secrets, explicit CORS and PostgreSQL TLS.
