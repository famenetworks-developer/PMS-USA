# Technology stack and project structure

PMS uses React 19 and TypeScript with Vite and Tailwind CSS in `frontend/`. The backend uses Go, Gin, GORM, PostgreSQL and JWT in `backend/`. Docker Compose defines PostgreSQL and Redis for local development. Evidence: `frontend/package.json`, `frontend/vite.config.ts`, `backend/go.mod`, `backend/cmd/api/main.go`, `docker-compose.yml`.
