## Browser-Native, Tokenless CSRF API

The purpose of this project is to showcase a secure, modern approach to building session-based authentication systems that is resilient against Cross-Site Request Forgery (CSRF) attacks without relying on traditional CSRF tokens.

It focuses on modern, browser-native CSRF defenses, leveraging `http.CrossOriginProtection` from Go 1.25+ to inspect request metadata and checking for a specific custom header that triggers CORS preflight requests, ensuring that only trusted origins can make cross-origin requests. The project is designed to be scalable, maintainable, and testable, with observability in mind, and follows clean architecture principles.

### Prerequisites

- [Go 1.27+](https://go.dev/)
- [Docker](https://www.docker.com/) (for running PostgreSQL and applying migrations)
- [Just](https://github.com/casey/just) (command runner, optional but recommended)
- A [Resend](https://resend.com/) API key for email delivery

### Setup & Running

1. **Environment Variables:**
   Create a `.env` file in the project root. Refer to `compose.yaml` service environment specifications and `internal/vars/config.go` for the required env variables.

2. **Build and Start Services:**
   Use the included `just` target to build and start the services via Docker Compose:

   ```bash
   just svc-up-db
   just svc-build
   just svc-up-api
   ```

   If you want to run directly through `go run ./...` or use `air` in local development, you have to ensure the database is up and running, and the migrations are applied before starting the API.

#### Application Stack

| Category         | Technology       |
| ---------------- | ---------------- |
| Language         | Go 1.25+         |
| Router           | `go-chi/chi`     |
| Database         | PostgreSQL       |
| DB Driver        | `pgx/v5`         |
| Query Generation | `sqlc`           |
| Migrations       | `golang-migrate` |
| Logging          | `zap`            |
| Email            | `resend-go`      |
| Containerization | Docker           |
| Rate Limiting    | `x/time/rate`    |
