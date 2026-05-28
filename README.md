# Golang Example Backend

A beginner-friendly production-style REST API backend built with Go, Gin, GORM, PostgreSQL, JWT authentication, bcrypt password hashing, and layered architecture.

## Features

- User registration
- User login
- JWT authentication and protected routes
- Get current user profile
- Update user profile
- Delete user profile
- Get all users
- PostgreSQL database with GORM migrations
- Environment variables from `.env`

## Project Structure

- `cmd/` — application entry point
- `internal/config/` — config and database connection
- `internal/models/` — database models
- `internal/dto/` — request/response payloads
- `internal/repositories/` — data access and repository pattern
- `internal/services/` — business logic
- `internal/handlers/` — HTTP handlers
- `internal/middleware/` — JWT auth middleware
- `internal/routes/` — route setup
- `internal/utils/` — JWT, password, and response helpers

## Setup

This project uses Docker Compose for PostgreSQL and pgAdmin. Because there is no `.env.example`, create `.env` manually.

1. Install prerequisites:
   - Go 1.22 or newer
   - Docker and Docker Compose

2. Clone the repository or open the project folder:

```bash
git clone <repo-url> Golong-Example-Backend
cd Golong-Example-Backend
```

3. Start PostgreSQL and pgAdmin with Docker Compose:

```bash
docker compose -f compose.yml up -d
```

4. Create a `.env` file in the project root with the following values:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=golongdb
JWT_SECRET=replace_with_a_strong_secret
JWT_EXPIRES_IN=24h
SERVER_PORT=8080
```

5. Initialize Go modules and download dependencies:

```bash
go mod tidy
```

6. Run the server:

```bash
go run ./cmd/server
```

7. Verify the database and admin UI:
   - PostgreSQL: `localhost:5432`
   - pgAdmin: `http://localhost:8081`
   - pgAdmin default login:
     - Email: `user@example.com`
     - Password: `mypassword`

8. Open the API on `http://localhost:8080` or your configured `SERVER_PORT`.

## Example Endpoints

- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `GET /api/v1/users/profile`
- `PUT /api/v1/users/profile`
- `DELETE /api/v1/users/profile`
- `GET /api/v1/users`

## Example cURL

### Register

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","email":"alice@example.com","password":"Secret123"}'
```

### Login

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"alice@example.com","password":"Secret123"}'
```

### Get profile

```bash
curl http://localhost:8080/api/v1/users/profile \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

### Update profile

```bash
curl -X PUT http://localhost:8080/api/v1/users/profile \
  -H "Authorization: Bearer <JWT_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice Updated","password":"NewSecret123"}'
```

### Delete profile

```bash
curl -X DELETE http://localhost:8080/api/v1/users/profile \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

### Get all users

```bash
curl http://localhost:8080/api/v1/users \
  -H "Authorization: Bearer <JWT_TOKEN>"
```

## Postman Example

1. Create a new collection.
2. Add requests for `/api/v1/auth/register`, `/api/v1/auth/login`, `/api/v1/users/profile`, and `/api/v1/users`.
3. Use `Authorization: Bearer <JWT_TOKEN>` for protected routes.
4. Send example JSON payloads as shown above.

## Notes

- The project uses a layered request flow: Route -> Handler -> Service -> Repository -> Database.
- Passwords are hashed using bcrypt.
- JWT tokens are signed with a secret loaded from `.env`.

## Swagger API Documentation

This project includes Swagger/OpenAPI documentation using Swaggo.

### Install Swagger CLI

Install the `swag` CLI tool:

```bash
go install github.com/swaggo/swag/cmd/swag@latest
```

Add Go binary path to your shell if `swag` command is not found:

```bash
export PATH=$PATH:$(go env GOPATH)/bin
```

Verify installation:

```bash
swag --version
```

### Generate Swagger Documentation

Generate Swagger files from annotations:

```bash
swag init -g cmd/server/main.go
```

After generation, a `docs/` folder will be created automatically:

```text
docs/
 ├── docs.go
 ├── swagger.json
 └── swagger.yaml
```

### Swagger Route

Swagger UI is available at:

```text
http://localhost:8080/swagger/index.html
```

### Enable Swagger in Router

Swagger route is registered in `internal/routes/router.go`:

```go
router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
```

### Import Generated Docs

Import the generated Swagger docs in `cmd/server/main.go`:

```go
import (
    _ "github.com/poonchub_nanawan/Golong-Example-Backend/docs"
)
```

### Swagger API Metadata

Example Swagger configuration:

```go
// @title Golang Example Backend API
// @version 1.0
// @description REST API using Gin + GORM + PostgreSQL
// @description This API provides authentication and user management features.

// @host localhost:8080
// @BasePath /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
```

### Example Swagger Annotation

Example endpoint documentation:

```go
// Register godoc
// @Summary Register user
// @Description Create a new user account
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.RegisterRequest true "Register Request"
// @Success 201 {object} dto.AuthResponse
// @Failure 400 {object} utils.ErrorResponse
// @Router /auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
```

### Swagger Security

Protected routes use JWT Bearer authentication.

To authorize requests in Swagger UI:

1. Open Swagger UI
2. Click the `Authorize` button
3. Enter:

```text
Bearer <YOUR_JWT_TOKEN>
```

4. Click `Authorize`

You can now test protected endpoints directly from Swagger UI.

### Regenerate Swagger Docs

Whenever annotations are updated, regenerate Swagger docs:

```bash
swag init -g cmd/server/main.go
```
