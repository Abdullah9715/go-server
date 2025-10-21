package main

import (
	"log"
	"net/http"

	"go-server/routes"
)

func main() {
	// Initialize routes
	router := routes.SetupRoutes()

	// Start server
	log.Println("Server starting on http://localhost:8080")
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
