# Go + React RealWorld

Standalone Conduit implementation with:

- Go backend in `apps/api-go`
- React + Vite frontend in `apps/web`
- Official RealWorld API references in `api`
- Docker Compose setup in `docker-compose.yml`

## Project layout

- `apps/api-go`: Go API, seed command, and backend tests
- `apps/web`: React web client and frontend tests
- `api`: OpenAPI file, Postman collection, and API test helper script

## Requirements

- Node.js 20+
- Go 1.25+
- PostgreSQL 16+ for local database mode
- Docker Desktop if you want to run the full stack with containers

## Quick start

### Run with Docker

1. Install root dependencies:
   `npm install`
2. Start PostgreSQL, API, and web app:
   `npm run docker-up`

The services will be available at:

- Web: `http://localhost:5173`
- API: `http://localhost:3000/api`

### Run locally without Docker

1. Copy `.env.example` to `.env`
2. Install dependencies:
   `npm install`
   `cd apps/web && npm install`
3. Start PostgreSQL locally and make sure `DATABASE_URL` points to it
4. Start the Go API:
   `npm run dev:api`
5. Start the React app in another terminal:
   `npm run dev:web`

## Common commands

- `npm run dev`: start backend and frontend together
- `npm run test`: run Go tests and frontend tests
- `npm run build`: build backend and frontend
- `npm run seed`: insert demo users and an article
- `npm run postman-test`: run the preserved Postman collection against `http://localhost:3000/api`

## API reference and tests

The `api` directory is intentionally kept as part of this repository:

- `api/openapi.yml`: API contract reference
- `api/Conduit.postman_collection.json`: Postman regression collection
- `api/run-api-tests.sh`: helper script for Newman-based API verification

Example:

```bash
npm run postman-test
```
