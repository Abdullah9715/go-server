# Complete cURL Commands for Go Authentication API

Base URL: `http://localhost:8080`

## 📝 Authentication Endpoints

### 1. Register a New User

```bash
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "password": "password123",
    "age": 30,
    "role": "viewer"
  }'
```

**Response (201 Created):**

```json
{
  "id": "generated-id",
  "name": "John Doe",
  "email": "john@example.com",
  "age": 30,
  "role": "viewer",
  "created_at": "2025-10-21T10:00:00Z",
  "updated_at": "2025-10-21T10:00:00Z"
}
```

### 2. Login (Get Access Token)

```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@example.com",
    "password": "password123"
  }'
```

**Response (200 OK):**

```json
{
  "token": "your-access-token-here",
  "user": {
    "id": "2",
    "name": "Admin User",
    "email": "admin@example.com",
    "age": 30,
    "role": "admin",
    "created_at": "2025-10-21T10:00:00Z",
    "updated_at": "2025-10-21T10:00:00Z"
  }
}
```

### 3. Get Current User Info

```bash
curl -X GET http://localhost:8080/auth/me \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

### 4. Logout

```bash
curl -X POST http://localhost:8080/auth/logout \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

**Response: 204 No Content**

### 5. Update Password

```bash
curl -X PUT http://localhost:8080/auth/password \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -H "Content-Type: application/json" \
  -d '{
    "old_password": "password123",
    "new_password": "newpassword456"
  }'
```

**Response: 204 No Content**

### 6. Forgot Password (Request Reset Token)

```bash
curl -X POST http://localhost:8080/auth/forgot-password \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com"
  }'
```

**Response (200 OK):**

```json
{
  "message": "Reset token generated successfully",
  "reset_token": "abc123def456..."
}
```

### 7. Reset Password (Using Reset Token)

```bash
curl -X POST http://localhost:8080/auth/reset-password \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "reset_token": "abc123def456...",
    "new_password": "mynewpassword123"
  }'
```

**Response: 204 No Content**

---

## 👥 User Management Endpoints

### 8. Get All Users (Public - No Auth Required)

```bash
curl -X GET http://localhost:8080/users
```

**Response (200 OK):**

```json
[
  {
    "id": "1",
    "name": "Super Admin",
    "email": "superadmin@example.com",
    "age": 35,
    "role": "super_admin",
    "created_at": "2025-10-21T10:00:00Z",
    "updated_at": "2025-10-21T10:00:00Z"
  },
  {
    "id": "2",
    "name": "Admin User",
    "email": "admin@example.com",
    "age": 30,
    "role": "admin",
    "created_at": "2025-10-21T10:00:00Z",
    "updated_at": "2025-10-21T10:00:00Z"
  }
]
```

### 9. Get User by ID (Public - No Auth Required)

```bash
curl -X GET http://localhost:8080/users/1
```

**Response (200 OK):**

```json
{
  "id": "1",
  "name": "Super Admin",
  "email": "superadmin@example.com",
  "age": 35,
  "role": "super_admin",
  "created_at": "2025-10-21T10:00:00Z",
  "updated_at": "2025-10-21T10:00:00Z"
}
```

### 10. Create User (Admin & Super Admin Only)

```bash
curl -X POST http://localhost:8080/users \
  -H "Authorization: Bearer YOUR_ADMIN_TOKEN_HERE" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "New User",
    "email": "newuser@example.com",
    "age": 25
  }'
```

**Response (201 Created):**

```json
{
  "id": "generated-id",
  "name": "New User",
  "email": "newuser@example.com",
  "age": 25,
  "role": "viewer",
  "created_at": "2025-10-21T10:00:00Z",
  "updated_at": "2025-10-21T10:00:00Z"
}
```

### 11. Update User (Admin & Super Admin Only)

```bash
curl -X PUT http://localhost:8080/users/1 \
  -H "Authorization: Bearer YOUR_ADMIN_TOKEN_HERE" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Updated Name",
    "email": "updated@example.com",
    "age": 31
  }'
```

**Response (200 OK):**

```json
{
  "id": "1",
  "name": "Updated Name",
  "email": "updated@example.com",
  "age": 31,
  "role": "super_admin",
  "created_at": "2025-10-21T10:00:00Z",
  "updated_at": "2025-10-21T10:00:00Z"
}
```

### 12. Delete User (Super Admin Only)

```bash
curl -X DELETE http://localhost:8080/users/5 \
  -H "Authorization: Bearer YOUR_SUPERADMIN_TOKEN_HERE"
```

**Response: 204 No Content**

---

## 🔄 Complete Workflow Examples

### Example 1: Register, Login, and Access Protected Route

```bash
# Step 1: Register a new user
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test User",
    "email": "test@example.com",
    "password": "test123",
    "age": 25,
    "role": "viewer"
  }'

# Step 2: Login to get token
TOKEN=$(curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "test123"
  }' | grep -o '"token":"[^"]*' | cut -d'"' -f4)

# Step 3: Get your user info
curl -X GET http://localhost:8080/auth/me \
  -H "Authorization: Bearer $TOKEN"

# Step 4: Update your password
curl -X PUT http://localhost:8080/auth/password \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "old_password": "test123",
    "new_password": "newpass456"
  }'
```

### Example 2: Login as Admin and Manage Users

```bash
# Step 1: Login as admin
ADMIN_TOKEN=$(curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@example.com",
    "password": "password123"
  }' | grep -o '"token":"[^"]*' | cut -d'"' -f4)

# Step 2: Create a new user
curl -X POST http://localhost:8080/users \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Another User",
    "email": "another@example.com",
    "age": 28
  }'

# Step 3: Get all users
curl -X GET http://localhost:8080/users

# Step 4: Update a user
curl -X PUT http://localhost:8080/users/4 \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Updated User",
    "email": "updated@example.com",
    "age": 29
  }'

# Step 5: Try to delete (will fail - admin can't delete)
curl -X DELETE http://localhost:8080/users/5 \
  -H "Authorization: Bearer $ADMIN_TOKEN"
# Response: 403 Forbidden
```

### Example 3: Super Admin Operations

```bash
# Step 1: Login as super admin
SUPERADMIN_TOKEN=$(curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "superadmin@example.com",
    "password": "password123"
  }' | grep -o '"token":"[^"]*' | cut -d'"' -f4)

# Step 2: Create a user
curl -X POST http://localhost:8080/users \
  -H "Authorization: Bearer $SUPERADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test User",
    "email": "testuser@example.com",
    "age": 27
  }'

# Step 3: Update the user
curl -X PUT http://localhost:8080/users/5 \
  -H "Authorization: Bearer $SUPERADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Modified User",
    "email": "modified@example.com",
    "age": 30
  }'

# Step 4: Delete the user (only super admin can do this)
curl -X DELETE http://localhost:8080/users/5 \
  -H "Authorization: Bearer $SUPERADMIN_TOKEN"
```

### Example 4: Password Reset Flow

```bash
# Step 1: Request password reset
RESET_RESPONSE=$(curl -X POST http://localhost:8080/auth/forgot-password \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com"
  }')

echo $RESET_RESPONSE
# Copy the reset_token from response

# Step 2: Reset password using the token
curl -X POST http://localhost:8080/auth/reset-password \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "reset_token": "PASTE_TOKEN_HERE",
    "new_password": "mynewpassword"
  }'

# Step 3: Login with new password
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "mynewpassword"
  }'
```

### Example 5: Test Role-Based Access Control

```bash
# Login as viewer
VIEWER_TOKEN=$(curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "viewer@example.com",
    "password": "password123"
  }' | grep -o '"token":"[^"]*' | cut -d'"' -f4)

# Try to create user (should fail - viewer can't create)
curl -X POST http://localhost:8080/users \
  -H "Authorization: Bearer $VIEWER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Should Fail",
    "email": "fail@example.com",
    "age": 25
  }'
# Expected: 403 Forbidden

# But viewer can read
curl -X GET http://localhost:8080/users \
  -H "Authorization: Bearer $VIEWER_TOKEN"
# Expected: 200 OK with user list
```

---

## 🧪 Testing All Endpoints in Order

```bash
#!/bin/bash
# Complete test script

echo "=== Testing Go Authentication API ==="
BASE_URL="http://localhost:8080"

echo -e "\n1. Register new user..."
curl -X POST $BASE_URL/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Test User","email":"testapi@example.com","password":"test123","age":25}'

echo -e "\n\n2. Login as admin..."
curl -X POST $BASE_URL/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","password":"password123"}'

echo -e "\n\n3. Get all users..."
curl -X GET $BASE_URL/users

echo -e "\n\n4. Get user by ID..."
curl -X GET $BASE_URL/users/1

echo -e "\n\n5. Test forgot password..."
curl -X POST $BASE_URL/auth/forgot-password \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com"}'

echo -e "\n\nAll tests completed!"
```

---

## 📊 Expected Response Codes

| Endpoint              | Method | Success Code | Auth Required | Min Role    |
| --------------------- | ------ | ------------ | ------------- | ----------- |
| /auth/register        | POST   | 201          | No            | -           |
| /auth/login           | POST   | 200          | No            | -           |
| /auth/me              | GET    | 200          | Yes           | Any         |
| /auth/logout          | POST   | 204          | Yes           | Any         |
| /auth/password        | PUT    | 204          | Yes           | Any         |
| /auth/forgot-password | POST   | 200          | No            | -           |
| /auth/reset-password  | POST   | 204          | No            | -           |
| /users                | GET    | 200          | No            | -           |
| /users/{id}           | GET    | 200          | No            | -           |
| /users                | POST   | 201          | Yes           | Admin       |
| /users/{id}           | PUT    | 200          | Yes           | Admin       |
| /users/{id}           | DELETE | 204          | Yes           | Super Admin |

---

## 🔑 Default Test Credentials

| Email                  | Password    | Role        |
| ---------------------- | ----------- | ----------- |
| superadmin@example.com | password123 | super_admin |
| admin@example.com      | password123 | admin       |
| viewer@example.com     | password123 | viewer      |
| john.doe@example.com   | password123 | viewer      |
| jane.smith@example.com | password123 | viewer      |

---

## 💡 Tips

1. **Save tokens in variables:**

   ```bash
   TOKEN=$(curl ... | jq -r '.token')
   ```

2. **Pretty print JSON responses:**

   ```bash
   curl ... | jq '.'
   ```

3. **See full response headers:**

   ```bash
   curl -v ...
   ```

4. **Test with different users:**

   - Login as viewer, admin, and super admin
   - Try operations beyond your role permissions
   - Verify 403 Forbidden responses

5. **Token format:**
   - Always use: `Authorization: Bearer YOUR_TOKEN`
   - No quotes around the token in the header
