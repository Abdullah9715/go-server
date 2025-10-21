package routes

import (
	"fmt"
	"net/http"
	"time"

	"go-server/controllers"
	"go-server/database"
	"go-server/middleware"
	"go-server/models"

	"github.com/gorilla/mux"
)

func SetupRoutes() *mux.Router {
	router := mux.NewRouter()
	
	userController := controllers.NewUserController()
	authController := controllers.NewAuthController()

	// Root and health check routes
	router.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"message": "Welcome to Go User Authentication API",
			"version": "1.0.0",
			"status": "running",
			"endpoints": {
				"auth": "/auth/*",
				"users": "/users",
				"health": "/health"
			},
			"documentation": "See README.md or CURL_COMMANDS.md"
		}`))
	}).Methods("GET")

	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		
		dbStatus := "disconnected"
		dbMessage := "Database is not connected - running in memory mode"
		if database.CheckConnection() {
			dbStatus = "connected"
			dbMessage = "Database is connected and healthy"
		}
		
		response := fmt.Sprintf(`{
			"status": "healthy",
			"timestamp": "%s",
			"database": {
				"status": "%s",
				"message": "%s"
			},
			"mode": "%s"
		}`, time.Now().Format(time.RFC3339), dbStatus, dbMessage, 
		func() string {
			if database.CheckConnection() {
				return "persistent"
			}
			return "in-memory"
		}())
		
		w.Write([]byte(response))
	}).Methods("GET")

	// Public authentication routes (no auth required)
	authRouter := router.PathPrefix("/auth").Subrouter()
	authRouter.HandleFunc("/register", authController.Register).Methods("POST")
	authRouter.HandleFunc("/login", authController.Login).Methods("POST")
	authRouter.HandleFunc("/forgot-password", authController.ForgotPassword).Methods("POST")
	authRouter.HandleFunc("/reset-password", authController.ResetPassword).Methods("POST")

	// Protected authentication routes (auth required)
	authProtected := router.PathPrefix("/auth").Subrouter()
	authProtected.Use(func(next http.Handler) http.Handler {
		return middleware.AuthMiddleware(next)
	})
	authProtected.HandleFunc("/logout", authController.Logout).Methods("POST")
	authProtected.HandleFunc("/me", authController.GetMe).Methods("GET")
	authProtected.HandleFunc("/password", authController.UpdatePassword).Methods("PUT")

	// Public user routes (read-only)
	router.HandleFunc("/users", userController.GetAllUsers).Methods("GET")
	router.HandleFunc("/users/{id}", userController.GetUser).Methods("GET")

	// Protected user routes - Viewer can read (already public above)
	
	// Protected user routes - Admin can create and update
	adminUserRouter := router.PathPrefix("/users").Subrouter()
	adminUserRouter.Use(func(next http.Handler) http.Handler {
		return middleware.AuthMiddleware(next)
	})
	adminUserRouter.Use(func(next http.Handler) http.Handler {
		return middleware.RoleMiddleware(models.RoleAdmin, models.RoleSuperAdmin)(next)
	})
	adminUserRouter.HandleFunc("", userController.CreateUser).Methods("POST")
	adminUserRouter.HandleFunc("/{id}", userController.UpdateUser).Methods("PUT")

	// Protected user routes - Super Admin can delete
	superAdminUserRouter := router.PathPrefix("/users").Subrouter()
	superAdminUserRouter.Use(func(next http.Handler) http.Handler {
		return middleware.AuthMiddleware(next)
	})
	superAdminUserRouter.Use(func(next http.Handler) http.Handler {
		return middleware.RoleMiddleware(models.RoleSuperAdmin)(next)
	})
	superAdminUserRouter.HandleFunc("/{id}", userController.DeleteUser).Methods("DELETE")

	return router
}
