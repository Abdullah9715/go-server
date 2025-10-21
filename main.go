package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"go-server/config"
	"go-server/database"
	"go-server/routes"
)

func main() {
	// Print banner
	printBanner()

	// Load configuration
	log.Println("📋 Loading configuration...")
	cfg := config.LoadConfig()

	// Initialize database connection
	log.Println("🗄️  Initializing database connection...")
	if err := database.InitDB(cfg); err != nil {
		log.Printf("⚠️  WARNING: Database connection failed: %v\n", err)
		log.Println("⚠️  Server will continue running in IN-MEMORY MODE")
		log.Println("⚠️  All data will be stored in memory and lost on restart")
	}

	// Initialize routes
	log.Println("🚀 Setting up routes...")
	router := routes.SetupRoutes()

	// Server address
	serverAddr := fmt.Sprintf(":%s", cfg.Port)

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
		<-sigChan

		log.Println("\n🛑 Shutting down server...")
		database.CloseDB()
		os.Exit(0)
	}()

	// Print status
	printStatus(cfg)

	// Start server
	log.Printf("✅ Server is running on http://localhost%s\n", serverAddr)
	log.Println("Press Ctrl+C to stop the server")
	log.Println(strings.Repeat("=", 60))

	if err := http.ListenAndServe(serverAddr, router); err != nil {
		log.Fatal("❌ Server failed to start:", err)
	}
}

func printBanner() {
	banner := `
╔═══════════════════════════════════════════════════════════╗
║                                                           ║
║     🚀  Go User Authentication API Server                ║
║     📦  Version: 1.0.0                                    ║
║     🔐  With Role-Based Access Control                    ║
║                                                           ║
╚═══════════════════════════════════════════════════════════╝
`
	fmt.Println(banner)
}

func printStatus(cfg *config.Config) {
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("📊 SERVER STATUS")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("🌐 Server Address:    http://localhost:%s\n", cfg.Port)
	fmt.Printf("🌍 Environment:       %s\n", cfg.Env)

	if database.IsConnected {
		fmt.Println("💾 Database:          ✅ CONNECTED (PostgreSQL)")
		fmt.Printf("   Host:              %s:%s\n", cfg.DBHost, cfg.DBPort)
		fmt.Printf("   Database:          %s\n", cfg.DBName)
	} else {
		fmt.Println("💾 Database:          ❌ NOT CONNECTED")
		fmt.Println("   Mode:              ⚠️  IN-MEMORY (Data not persistent)")
		fmt.Println("")
		fmt.Println("💡 To connect PostgreSQL:")
		fmt.Println("   1. Install PostgreSQL:  brew install postgresql")
		fmt.Println("   2. Start service:       brew services start postgresql")
		fmt.Printf("   3. Create database:     createdb %s\n", cfg.DBName)
		fmt.Println("   4. Restart server:      go run main.go")
	}

	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("📚 API Documentation:")
	fmt.Println("   • README.md         - Full documentation")
	fmt.Println("   • CURL_COMMANDS.md  - API examples")
	fmt.Println("   • API_GUIDE.md      - Quick reference")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("🔗 Quick Links:")
	fmt.Printf("   • Root:             http://localhost:%s/\n", cfg.Port)
	fmt.Printf("   • Health Check:     http://localhost:%s/health\n", cfg.Port)
	fmt.Printf("   • Users:            http://localhost:%s/users\n", cfg.Port)
	fmt.Printf("   • Login:            http://localhost:%s/auth/login\n", cfg.Port)
	fmt.Println(strings.Repeat("=", 60))
}
