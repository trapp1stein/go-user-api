# go-user-api
Minimal REST API with Golang (Gin), PostgreSQL and Docker.

## Features
- CRUD operations on User
- Docker & docker-compose ready
- Example requests included

## Run locally
1. `docker-compose up --build`
2. API: `http://localhost:8080/api/users`

## Example
```bash
# Create user
curl -X POST -H "Content-Type: application/json" -d '{"name":"Halil","email":"halil@example.com"}' http://localhost:8080/api/users
