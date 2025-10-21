# PostgreSQL Database Setup Guide

## Overview

The Go server now supports PostgreSQL database integration with automatic fallback to in-memory mode if the database is not available.

## Features

- ✅ Automatic database connection with retry
- ✅ Graceful fallback to in-memory mode
- ✅ Clear status messages
- ✅ Automatic database migrations
- ✅ Connection pooling
- ⚠️ Server continues running even if DB is unavailable

## Quick Start

### 1. Install Dependencies

```bash
cd /Users/techloset/Documents/Dev/go-server
go get github.com/joho/godotenv github.com/lib/pq
go mod tidy
```

### 2. Install PostgreSQL (if not installed)

**macOS:**
```bash
brew install postgresql@15
brew services start postgresql
```

**Ubuntu/Debian:**
```bash
sudo apt-get update
sudo apt-get install postgresql postgresql-contrib
sudo systemctl start postgresql
```

**Windows:**
Download and install from: https://www.postgresql.org/download/windows/

### 3. Create Database

```bash
# Create the database
createdb go_server_db

# Or using psql
psql postgres
CREATE DATABASE go_server_db;
\q
```

### 4. Configure Environment

Edit `.env` file with your database credentials:

```env
# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password_here
DB_NAME=go_server_db
DB_SSLMODE=disable
```

### 5. Run the Server

```bash
go run main.go
```

## Expected Output

### With Database Connected:

```
╔═══════════════════════════════════════════════════════════╗
║                                                           ║
║     🚀  Go User Authentication API Server                ║
║     📦  Version: 1.0.0                                    ║
║     🔐  With Role-Based Access Control                    ║
║                                                           ║
╚═══════════════════════════════════════════════════════════╝

📋 Loading configuration...
🗄️  Initializing database connection...
Attempting to connect to PostgreSQL database...
✅ Successfully connected to PostgreSQL database
Running database migrations...
✅ Database migrations completed successfully
🚀 Setting up routes...

============================================================
📊 SERVER STATUS
============================================================
🌐 Server Address:    http://localhost:8080
🌍 Environment:       development
💾 Database:          ✅ CONNECTED (PostgreSQL)
   Host:              localhost:5432
   Database:          go_server_db
============================================================
📚 API Documentation:
   • README.md         - Full documentation
   • CURL_COMMANDS.md  - API examples
   • API_GUIDE.md      - Quick reference
============================================================
🔗 Quick Links:
   • Root:             http://localhost:8080/
   • Health Check:     http://localhost:8080/health
   • Users:            http://localhost:8080/users
   • Login:            http://localhost:8080/auth/login
============================================================
✅ Server is running on http://localhost:8080
Press Ctrl+C to stop the server
============================================================
```

### Without Database (In-Memory Mode):

```
╔═══════════════════════════════════════════════════════════╗
║                                                           ║
║     🚀  Go User Authentication API Server                ║
║     📦  Version: 1.0.0                                    ║
║     🔐  With Role-Based Access Control                    ║
║                                                           ║
╚═══════════════════════════════════════════════════════════╝

📋 Loading configuration...
🗄️  Initializing database connection...
Attempting to connect to PostgreSQL database...
❌ Database is not accessible: dial tcp [::1]:5432: connect: connection refused
⚠️  Server will continue running without database connection
💡 To connect to database:
   1. Start PostgreSQL server
   2. Create database: createdb go_server_db
   3. Restart the server
⚠️  WARNING: Database connection failed: dial tcp [::1]:5432: connect: connection refused
⚠️  Server will continue running in IN-MEMORY MODE
⚠️  All data will be stored in memory and lost on restart
🚀 Setting up routes...

============================================================
📊 SERVER STATUS
============================================================
🌐 Server Address:    http://localhost:8080
🌍 Environment:       development
💾 Database:          ❌ NOT CONNECTED
   Mode:              ⚠️  IN-MEMORY (Data not persistent)

💡 To connect PostgreSQL:
   1. Install PostgreSQL:  brew install postgresql
   2. Start service:       brew services start postgresql
   3. Create database:     createdb go_server_db
   4. Restart server:      go run main.go
============================================================
📚 API Documentation:
   • README.md         - Full documentation
   • CURL_COMMANDS.md  - API examples
   • API_GUIDE.md      - Quick reference
============================================================
🔗 Quick Links:
   • Root:             http://localhost:8080/
   • Health Check:     http://localhost:8080/health
   • Users:            http://localhost:8080/users
   • Login:            http://localhost:8080/auth/login
============================================================
✅ Server is running on http://localhost:8080
Press Ctrl+C to stop the server
============================================================
```

## Health Check Endpoint

Check database status at any time:

```bash
curl http://localhost:8080/health
```

**Response (Database Connected):**
```json
{
  "status": "healthy",
  "timestamp": "2025-10-21T10:00:00Z",
  "database": {
    "status": "connected",
    "message": "Database is connected and healthy"
  },
  "mode": "persistent"
}
```

**Response (In-Memory Mode):**
```json
{
  "status": "healthy",
  "timestamp": "2025-10-21T10:00:00Z",
  "database": {
    "status": "disconnected",
    "message": "Database is not connected - running in memory mode"
  },
  "mode": "in-memory"
}
```

## Database Schema

The following tables are created automatically:

### 1. `users` Table
```sql
CREATE TABLE users (
    id VARCHAR(255) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    age INTEGER,
    role VARCHAR(50) NOT NULL DEFAULT 'viewer',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
```

### 2. `reset_tokens` Table
```sql
CREATE TABLE reset_tokens (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) NOT NULL,
    token VARCHAR(255) UNIQUE NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
```

### 3. `auth_tokens` Table
```sql
CREATE TABLE auth_tokens (
    id SERIAL PRIMARY KEY,
    user_id VARCHAR(255) NOT NULL,
    token TEXT UNIQUE NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
```

## Environment Variables

All configuration is in `.env`:

```env
# Server Configuration
PORT=8080
HOST=localhost

# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=go_server_db
DB_SSLMODE=disable

# JWT Configuration
JWT_SECRET=your-secret-key-here

# Application Settings
ENV=development
LOG_LEVEL=info
```

## Troubleshooting

### Database Connection Refused

**Problem:** `dial tcp [::1]:5432: connect: connection refused`

**Solutions:**
1. Start PostgreSQL: `brew services start postgresql`
2. Check if running: `brew services list`
3. Verify port: `lsof -i :5432`

### Permission Denied

**Problem:** `FATAL: role "username" does not exist`

**Solutions:**
```bash
# Create user
createuser -s postgres

# Or set password
psql postgres
ALTER USER postgres WITH PASSWORD 'postgres';
\q
```

### Database Does Not Exist

**Problem:** `database "go_server_db" does not exist`

**Solution:**
```bash
createdb go_server_db
```

### Check PostgreSQL Status

```bash
# macOS
brew services list

# Ubuntu/Debian
sudo systemctl status postgresql

# Check if listening
lsof -i :5432
```

## Migration Strategy

When switching from in-memory to PostgreSQL:

1. Stop the server
2. Set up PostgreSQL database
3. Update `.env` with correct credentials
4. Restart server
5. Data will be migrated automatically on first run

## Production Considerations

1. **Security:**
   - Change default passwords
   - Use SSL/TLS (`DB_SSLMODE=require`)
   - Store credentials in secrets manager

2. **Performance:**
   - Adjust connection pool settings
   - Add indexes for frequently queried fields
   - Enable query logging for optimization

3. **Backup:**
   - Set up automated backups
   - Test restore procedures
   - Use replication for high availability

## Useful Commands

```bash
# Connect to database
psql go_server_db

# List all tables
\dt

# Describe table
\d users

# Query users
SELECT * FROM users;

# Drop database (careful!)
dropdb go_server_db

# Recreate database
createdb go_server_db
```

## Next Steps

1. Install and configure PostgreSQL
2. Run `go mod tidy` to install dependencies
3. Start the server with `go run main.go`
4. Test the API with the provided curl commands
5. Monitor database status via `/health` endpoint
