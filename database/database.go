package database

import (
	"database/sql"
	"fmt"
	"go-server/config"
	"log"
	"time"

	_ "github.com/lib/pq"
)

var DB *sql.DB
var IsConnected bool

// InitDB initializes the database connection
func InitDB(cfg *config.Config) error {
	connectionString := cfg.GetDatabaseURL()

	log.Println("Attempting to connect to PostgreSQL database...")

	db, err := sql.Open("postgres", connectionString)
	if err != nil {
		IsConnected = false
		log.Printf("❌ Failed to open database connection: %v", err)
		return err
	}

	// Set connection pool settings
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Test the connection
	if err := db.Ping(); err != nil {
		IsConnected = false
		log.Printf("❌ Database is not accessible: %v", err)
		log.Println("⚠️  Server will continue running without database connection")
		log.Println("💡 To connect to database:")
		log.Println("   1. Start PostgreSQL server")
		log.Printf("   2. Create database: createdb %s\n", cfg.DBName)
		log.Println("   3. Restart the server")
		return err
	}

	DB = db
	IsConnected = true
	log.Println("✅ Successfully connected to PostgreSQL database")

	// Run migrations
	if err := runMigrations(); err != nil {
		log.Printf("⚠️  Failed to run migrations: %v", err)
		return err
	}

	return nil
}

// runMigrations creates necessary tables
func runMigrations() error {
	if DB == nil {
		return fmt.Errorf("database not connected")
	}

	log.Println("Running database migrations...")

	// Create users table
	createUsersTable := `
	CREATE TABLE IF NOT EXISTS users (
		id VARCHAR(255) PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		email VARCHAR(255) UNIQUE NOT NULL,
		password VARCHAR(255) NOT NULL,
		age INTEGER,
		role VARCHAR(50) NOT NULL DEFAULT 'viewer',
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	
	CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
	CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);
	`

	if _, err := DB.Exec(createUsersTable); err != nil {
		return fmt.Errorf("failed to create users table: %v", err)
	}

	// Create reset_tokens table
	createResetTokensTable := `
	CREATE TABLE IF NOT EXISTS reset_tokens (
		id SERIAL PRIMARY KEY,
		email VARCHAR(255) NOT NULL,
		token VARCHAR(255) UNIQUE NOT NULL,
		expires_at TIMESTAMP NOT NULL,
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	
	CREATE INDEX IF NOT EXISTS idx_reset_tokens_token ON reset_tokens(token);
	CREATE INDEX IF NOT EXISTS idx_reset_tokens_email ON reset_tokens(email);
	`

	if _, err := DB.Exec(createResetTokensTable); err != nil {
		return fmt.Errorf("failed to create reset_tokens table: %v", err)
	}

	// Create auth_tokens table
	createAuthTokensTable := `
	CREATE TABLE IF NOT EXISTS auth_tokens (
		id SERIAL PRIMARY KEY,
		user_id VARCHAR(255) NOT NULL,
		token TEXT UNIQUE NOT NULL,
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		expires_at TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);
	
	CREATE INDEX IF NOT EXISTS idx_auth_tokens_token ON auth_tokens(token);
	CREATE INDEX IF NOT EXISTS idx_auth_tokens_user_id ON auth_tokens(user_id);
	`

	if _, err := DB.Exec(createAuthTokensTable); err != nil {
		return fmt.Errorf("failed to create auth_tokens table: %v", err)
	}

	log.Println("✅ Database migrations completed successfully")
	return nil
}

// CloseDB closes the database connection
func CloseDB() error {
	if DB != nil && IsConnected {
		log.Println("Closing database connection...")
		return DB.Close()
	}
	return nil
}

// GetDB returns the database instance
func GetDB() *sql.DB {
	return DB
}

// CheckConnection checks if database is connected
func CheckConnection() bool {
	return IsConnected && DB != nil
}
