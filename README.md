# Go User CRUD Server with Authentication & PostgreSQL

A complete RESTful API server built with Go featuring user management, JWT authentication, role-based access control, and PostgreSQL database integration with automatic fallback to in-memory mode.

## 🌟 Features

- ✅ User Authentication (Register, Login, Logout)
- ✅ Password Management (Update, Forgot, Reset)
- ✅ Role-Based Access Control (Super Admin, Admin, Viewer)
- ✅ PostgreSQL Database Integration
- ✅ Automatic fallback to in-memory mode if DB unavailable
- ✅ JWT-like Token Authentication
- ✅ Thread-safe operations
- ✅ Auto-reload in development mode with Air
- ✅ Environment-based configuration
- ✅ Pre-loaded dummy data for testing

## 📋 Prerequisites

- Go 1.21 or higher
- PostgreSQL (optional - server runs without it)
- Basic knowledge of REST APIs

## 🚀 Quick Start

### 1. Clone the Repository

```bash
git clone <your-repo-url>
cd go-server
```

### 2. Set Up Environment Variables

Copy the example environment file:

```bash
cp .env.example .env
```

Edit `.env` with your configuration:

```env
# Server Configuration
PORT=8080
HOST=localhost

# Database Configuration (PostgreSQL)
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password_here
DB_NAME=go_server_db
DB_SSLMODE=disable

# JWT Configuration
JWT_SECRET=your-super-secret-jwt-key-change-in-production

# Application Settings
ENV=development
LOG_LEVEL=info
```

**⚠️ Important:**

- Never commit `.env` to git (it's already in `.gitignore`)
- Always use `.env.example` as a template with safe placeholder values
- Change `JWT_SECRET` to a strong random string in production

### 3. Install Dependencies

```bash
go mod tidy
```

### 4. (Optional) Set Up PostgreSQL

If you want persistent storage:

```bash
# Install PostgreSQL (macOS)
brew install postgresql@15
brew services start postgresql

# Create database
createdb go_server_db

# Server will automatically create tables on first run
```

**Note:** If PostgreSQL is not available, the server will automatically run in **in-memory mode** with a clear warning message.

### 5. Run the Server

```bash
go run main.go
```

You'll see a status screen showing:

- ✅ Database connected (if PostgreSQL is running)
- ⚠️ In-memory mode (if PostgreSQL is not available)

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
