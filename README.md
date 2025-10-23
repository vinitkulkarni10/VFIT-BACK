# vfitbackend - Startup-ready Golang Backend (Starter)

## Quick start

1. Ensure PostgreSQL is running and create database `fitnessapp`
2. Set environment variables if needed:
   - `DATABASE_URL` (optional) - default used if not set
   - `APP_PORT` (optional, default 8080)
   - `JWT_SECRET` (optional)
3. Run:
   ```bash
   go mod tidy
   go run cmd/main.go
   ```
4. Test endpoints:
   - POST /api/auth/register
   - POST /api/auth/login
   - GET /api/gyms
