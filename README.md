# Go User Age API

REST API for managing users with `name` and `dob`. The date of birth is stored in Postgres, and age is calculated dynamically in Go when users are fetched.

## Stack

- GoFiber for HTTP routing
- PostgreSQL with sqlc-style generated data access in `db/sqlc`
- Uber Zap for structured logging
- go-playground/validator for request validation
- Goose migrations
- Docker Compose for local Postgres, migrations, and API runtime

## Project Structure

```text
cmd/server/main.go
config/
db/migrations/
db/query/
db/sqlc/
internal/
  handler/
  repository/
  service/
  routes/
  middleware/
  models/
  logger/
```

## Run With Docker

```bash
docker compose up --build
```

The API listens on `http://localhost:8080`.

## Run Locally

Install Go, sqlc, goose, and PostgreSQL. Then:

```bash
cp .env.example .env
go mod tidy
goose -dir db/migrations postgres "$DATABASE_URL" up
go run ./cmd/server
```

To regenerate database code after changing SQL:

```bash
sqlc generate
```

## API

### Create User

```http
POST /users
Content-Type: application/json

{
  "name": "Alice",
  "dob": "1990-05-10"
}
```

Returns `201 Created`:

```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10"
}
```

### Get User

```http
GET /users/1
```

```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 36
}
```

### List Users

```http
GET /users?page=1&limit=20
```

Returns users with dynamically calculated ages.

### Update User

```http
PUT /users/1
Content-Type: application/json

{
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

### Delete User

```http
DELETE /users/1
```

Returns `204 No Content`.

## Error Handling

Errors return a JSON body:

```json
{
  "error": "user not found"
}
```

Common status codes:

- `400` for invalid IDs, malformed JSON, invalid DOB format, or future DOBs
- `404` when a user does not exist
- `500` for unexpected server/database errors

## Tests

```bash
go test ./...
```

The age calculation is unit tested, including before-birthday, birthday, after-birthday, and leap-day cases.
