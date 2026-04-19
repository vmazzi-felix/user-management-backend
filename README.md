# User Management Backend

This is the Go backend for the User Management application.

## Features
- Provides a RESTful-ish API for HTMX.
- Connects to a Postgres database.
- Automatic table creation on startup.

## Environment Variables
- `DATABASE_URL`: Connection string for Postgres (e.g., `postgres://user:pass@host:port/dbname?sslmode=disable`).
- `PORT`: Port to listen on (default: 8080).

## Running with Docker
```bash
docker build -t user-backend .
docker run -e DATABASE_URL=... -p 8080:8080 user-backend
```
