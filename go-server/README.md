# Go User CRUD Server

A simple RESTful API server built with Go for managing users with CRUD operations.

## Prerequisites

- Go 1.21 or higher installed on your system
- Basic knowledge of REST APIs

## Installation

1. **Clone or navigate to the project directory:**

   ```bash
   cd /Users/techloset/Documents/Dev/go-server
   ```

2. **Install dependencies:**
   ```bash
   go mod tidy
   ```

## Running the Server

### Option 1: Normal Run (without auto-reload)

Start the server with:

```bash
go run main.go
```

### Option 2: Development Mode with Auto-Reload (Recommended)

For development, use `air` to automatically restart the server when you save changes:

1. **Install Air:**

   ```bash
   go install github.com/cosmtrek/air@latest
   ```

2. **Run with Air:**

   ```bash
   air
   ```

   Or if `air` is not in your PATH:

   ```bash
   ~/go/bin/air
   ```

The server will start on `http://localhost:8080` and automatically restart whenever you save changes to any `.go` file.

You should see:

```
Server starting on http://localhost:8080
```

**Benefits of using Air:**

- 🔄 Auto-restart on file changes
- ⚡ Fast rebuild and reload
- 🎨 Colored output for better readability
- 📝 Build error logging

## API Endpoints

### Get All Users

```bash
GET http://localhost:8080/users
```

**Example:**

```bash
curl http://localhost:8080/users
```

### Get User by ID

```bash
GET http://localhost:8080/users/{id}
```

**Example:**

```bash
curl http://localhost:8080/users/1
```

### Create User

```bash
POST http://localhost:8080/users
Content-Type: application/json
```

**Example:**

```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{
    "id": "1",
    "name": "John Doe",
    "email": "john@example.com",
    "age": 30
  }'
```

### Update User

```bash
PUT http://localhost:8080/users/{id}
Content-Type: application/json
```

**Example:**

```bash
curl -X PUT http://localhost:8080/users/1 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Updated",
    "email": "john.updated@example.com",
    "age": 31
  }'
```

### Delete User

```bash
DELETE http://localhost:8080/users/{id}
```

**Example:**

```bash
curl -X DELETE http://localhost:8080/users/1
```

## User Model

```json
{
  "id": "string",
  "name": "string",
  "email": "string",
  "age": number
}
```

## Project Structure

```
go-server/
├── main.go                    # Entry point and server initialization
├── go.mod                     # Go module definition
├── .air.toml                  # Air configuration for auto-reload
├── routes/
│   └── routes.go             # API route definitions
├── controllers/
│   └── user_controller.go    # HTTP request handlers
└── services/
    └── user_service.go       # Business logic and data storage
```

## Features

- ✅ In-memory data storage
- ✅ Thread-safe operations with mutex locks
- ✅ RESTful API design
- ✅ JSON request/response handling
- ✅ Pre-loaded dummy data for testing
- ✅ Full CRUD operations
- ✅ Auto-reload in development mode with Air

## Testing the API

After starting the server, you can test with the pre-loaded dummy users:

```bash
# Get all users (will return 5 dummy users)
curl http://localhost:8080/users

# Get a specific user
curl http://localhost:8080/users/1

# Create a new user
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"id":"6","name":"New User","email":"newuser@example.com","age":25}'

# Update a user
curl -X PUT http://localhost:8080/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Updated Name","email":"updated@example.com","age":35}'

# Delete a user
curl -X DELETE http://localhost:8080/users/1
```

## Notes

- The server uses in-memory storage, so all data will be lost when the server stops
- The server comes pre-loaded with 5 dummy users (IDs: 1-5)
- All operations are thread-safe
- Port 8080 must be available on your system

## License

MIT
