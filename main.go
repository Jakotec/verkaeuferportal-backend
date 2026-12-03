package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"
	"verkaeuferportal-backend/src/database"
	"verkaeuferportal-backend/src/generic"
	"verkaeuferportal-backend/src/middleware"
	"verkaeuferportal-backend/src/organizations/organizations_settings"

	"github.com/gorilla/mux"
)

func main() {
	// Initialize logger
	generic.InitLogger()

	// Load configuration
	err := generic.InitConfig()
	if err != nil {
		slog.Error("could not initialize config", "error", err)
		os.Exit(1)
	}

	// Connect to database
	db, err := database.Connect()
	if err != nil {
		slog.Error("could not connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()
	slog.Info("database connected")

	// Create routers
	router := mux.NewRouter()
	router.Use(middleware.CorsMiddleware)
	router.Use(middleware.SecurityHeaders)

	// internal endpoints
	internalRouter := router.PathPrefix("/internal").Subrouter()
	internalRouter.Handle("/users/invite", http.HandlerFunc(organizations_settings.InviteUser(db)))
	internalRouter.Handle("/users/resend-invitation", http.HandlerFunc(organizations_settings.ResendUserInvitation(db)))
	internalRouter.Handle("/users/delete", http.HandlerFunc(organizations_settings.DeleteUser(db)))

	// health check endpoint
	router.Handle("/health", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	}))

	// Start HTTP server
	startHTTPServer(generic.BackendPort, router)
}

func startHTTPServer(port string, handler http.Handler) {

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      handler,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 15 * time.Minute,
		IdleTimeout:  60 * time.Second,
	}

	slog.Info("http server listening")

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		slog.Error("server startup failed", "error", err)
		os.Exit(1)
	}
}
