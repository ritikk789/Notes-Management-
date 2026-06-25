# Notes Management API

Backend practical assessment implementation in Go. The service exposes a REST API for external clients and a gRPC API for internal service-to-service calls.

## Features

- JWT authentication with `golang-jwt/jwt`
- MongoDB `users` and `notes` collections
- `primitive.ObjectID` document IDs
- `userId` index on notes
- Clean handler, service, and repository layers
- Swagger UI at `/swagger/index.html`
- gRPC `NoteService` on a separate port
- Viper YAML configuration
- Bonus: pagination, title search, and soft delete

## Prerequisites

- Go 1.22 or newer
- MongoDB running locally, through Docker, or through MongoDB Atlas
- Optional for regeneration:
  - `protoc`
  - `protoc-gen-go`
  - `protoc-gen-go-grpc`
  - `swag`

Install optional Go tools:

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
go install github.com/swaggo/swag/cmd/swag@latest
```

## Configuration

Copy the example config:

```bash
cp config.example.yaml config.yaml
```

Example:

```yaml
server:
  rest_port: "8080"

grpc:
  port: "50051"

mongodb:
  uri: "mongodb://localhost:27017"
  database: "notes_db"

jwt:
  secret: "replace-with-a-secure-secret"
  expiry_hours: 24
```

## Run

Start MongoDB first, then run:

```bash
go mod tidy
go run ./cmd/api
```

REST server:

```text
http://localhost:8080
```

Swagger UI:

```text
http://localhost:8080/swagger/index.html
```

gRPC server:

```text
localhost:50051
```

## REST Endpoints

Auth:

```http
POST /auth/register
POST /auth/login
```

Notes, all requiring:

```http
Authorization: Bearer <token>
```

```http
POST /notes
GET /notes?page=1&limit=20&search=meeting
GET /notes/{id}
PUT /notes/{id}
DELETE /notes/{id}
```

## Example Requests

Register:

```bash
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","email":"john@example.com","password":"secret123"}'
```

Login:

```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"john@example.com","password":"secret123"}'
```

Create note:

```bash
curl -X POST http://localhost:8080/notes \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"title":"Meeting notes","content":"Discuss API implementation"}'
```

## gRPC

Proto file:

```text
proto/notes.proto
```

Regenerate stubs after installing `protoc`:

```bash
PATH="$PWD/bin:$PATH" ./bin/protoc --proto_path=proto \
  --go_out=proto/notespb --go_opt=paths=source_relative \
  --go-grpc_out=proto/notespb --go-grpc_opt=paths=source_relative \
  proto/notes.proto
```

The repository already includes Go stubs under:

```text
proto/notespb/
```

Example with `grpcurl`:

```bash
grpcurl -plaintext -d '{"id":"<note_object_id>"}' \
  localhost:50051 notes.NoteService/GetNote
```

```bash
grpcurl -plaintext -d '{"user_id":"<user_object_id>"}' \
  localhost:50051 notes.NoteService/ListNotes
```

## Project Structure

```text
cmd/api                 Application entrypoint
internal/auth           JWT creation and validation
internal/config         Viper config loading
internal/database       MongoDB connection and indexes
internal/grpcserver     gRPC handlers
internal/handler        REST handlers and router
internal/middleware     JWT middleware
internal/models         BSON/JSON models and DTOs
internal/repository     MongoDB repositories
internal/service        Business logic
proto                   Protocol Buffer definition and Go stubs
docs                    Swagger docs package
```
