# Go Authentication & Authorization API - Quick Reference

## Test Users (Password: `password123`)

| Email                  | Role        | Permissions          |
| ---------------------- | ----------- | -------------------- |
| superadmin@example.com | super_admin | Full access (CRUD)   |
| admin@example.com      | admin       | Create, Read, Update |
| viewer@example.com     | viewer      | Read only            |

## Quick Start

```bash
# 1. Install dependencies
go mod tidy

# 2. Run server
go run main.go
# OR with auto-reload
air

# 3. Login as admin
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","password":"password123"}'

# Save the token from response
```

## Authentication Routes (Public)

### Register

```bash
POST /auth/register
{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "password123",
  "age": 30,
  "role": "viewer"  // optional
}
```

### Login

```bash
POST /auth/login
{
  "email": "admin@example.com",
  "password": "password123"
}
```

### Forgot Password

```bash
POST /auth/forgot-password
{
  "email": "john@example.com"
}
```

### Reset Password

```bash
POST /auth/reset-password
{
  "email": "john@example.com",
  "reset_token": "token-from-forgot-password",
  "new_password": "newpass123"
}
```

## Authentication Routes (Protected - requires Bearer token)

### Get Current User

```bash
GET /auth/me
Authorization: Bearer <token>
```

### Update Password

```bash
PUT /auth/password
Authorization: Bearer <token>
{
  "old_password": "password123",
  "new_password": "newpass456"
}
```

### Logout

```bash
POST /auth/logout
Authorization: Bearer <token>
```

## User Routes

### Public (No Auth Required)

```bash
GET /users              # Get all users
GET /users/{id}         # Get user by ID
```

### Admin & Super Admin Only

```bash
POST /users             # Create user
Authorization: Bearer <admin-or-superadmin-token>
{
  "name": "New User",
  "email": "new@example.com",
  "age": 25
}

PUT /users/{id}         # Update user
Authorization: Bearer <admin-or-superadmin-token>
{
  "name": "Updated Name",
  "email": "updated@example.com",
  "age": 26
}
```

### Super Admin Only

```bash
DELETE /users/{id}      # Delete user
Authorization: Bearer <superadmin-token>
```

## Role Permissions Matrix

| Endpoint           | Viewer      | Admin       | Super Admin |
| ------------------ | ----------- | ----------- | ----------- |
| GET /users         | ✅ (public) | ✅ (public) | ✅ (public) |
| GET /users/{id}    | ✅ (public) | ✅ (public) | ✅ (public) |
| POST /users        | ❌          | ✅          | ✅          |
| PUT /users/{id}    | ❌          | ✅          | ✅          |
| DELETE /users/{id} | ❌          | ❌          | ✅          |
| All /auth/\*       | ✅          | ✅          | ✅          |

## Common Errors

- `401 Unauthorized` - Missing or invalid token
- `403 Forbidden` - Insufficient permissions (wrong role)
- `400 Bad Request` - Invalid input data
- `404 Not Found` - Resource doesn't exist
- `409 Conflict` - Email already exists

## Project Structure

```
go-server/
├── models/          # Data structures
├── controllers/     # HTTP handlers
├── services/        # Business logic
├── middleware/      # Auth & RBAC
├── routes/          # Route definitions
└── utils/           # Helper functions
```

## Development Tips

1. Use Air for auto-reload during development
2. All passwords are hashed with bcrypt
3. Reset tokens expire in 1 hour
4. Token format: userID:email:timestamp:random
5. In-memory storage (data lost on restart)

## Testing Flow

```bash
# 1. Login as different roles
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"viewer@example.com","password":"password123"}'

# 2. Try accessing protected routes
curl -X POST http://localhost:8080/users \
  -H "Authorization: Bearer <viewer-token>" \
  -H "Content-Type: application/json" \
  -d '{"name":"Test","email":"test@example.com","age":25}'
# ❌ Should get 403 Forbidden

# 3. Login as admin and try again
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","password":"password123"}'

curl -X POST http://localhost:8080/users \
  -H "Authorization: Bearer <admin-token>" \
  -H "Content-Type: application/json" \
  -d '{"name":"Test","email":"test@example.com","age":25}'
# ✅ Should succeed
```
