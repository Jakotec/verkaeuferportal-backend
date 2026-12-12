package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"
	"verkaeuferportal-backend/src/database"
	"verkaeuferportal-backend/src/generic"
	"verkaeuferportal-backend/src/middleware"
	"verkaeuferportal-backend/src/requirements_documents"
	"verkaeuferportal-backend/src/sessions"
	"verkaeuferportal-backend/src/users"
	"verkaeuferportal-backend/src/users/users_accountSettings"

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

	// public endpoints
	router.Handle("/users/login", middleware.IPRateLimiter(20, 10, 5, http.HandlerFunc(sessions.Login(db))))
	router.Handle("/users/reset-password-request", middleware.IPRateLimiter(3, 10, 5, http.HandlerFunc(users.ResetPasswordRequest(db))))
	router.Handle("/users/reset-password", middleware.IPRateLimiter(3, 10, 5, http.HandlerFunc(users.ResetPassword(db))))
	router.Handle("/users/load-invitation", middleware.IPRateLimiter(20, 10, 5, http.HandlerFunc(users.LoadInvitation(db))))
	router.Handle("/users/accept-invitation", middleware.IPRateLimiter(3, 10, 5, http.HandlerFunc(users.AcceptInvitation(db))))

	// api - user endpoints
	router.Handle("/users/invite", http.HandlerFunc(users.InviteUser(db)))
	router.Handle("/users/resend-invitation", http.HandlerFunc(users.ResendUserInvitation(db)))
	router.Handle("/users/delete", http.HandlerFunc(users.DeleteUser(db)))

	// api - document endpoints
	router.Handle("/documents/upload", http.HandlerFunc(requirements_documents.UploadDocumentAPI(db)))
	router.Handle("/documents/download", http.HandlerFunc(requirements_documents.DownloadDocumentAPI(db)))
	router.Handle("/documents/delete", http.HandlerFunc(requirements_documents.DeleteDocumentAPI(db)))
	router.Handle("/documents/replace", http.HandlerFunc(requirements_documents.ReplaceDocumentAPI(db)))

	// protected endpoints
	protectedRouter := router.PathPrefix("/protected").Subrouter()
	protectedRouter.Use(middleware.SessionMiddleware(db))
	protectedRouter.Handle("/users/check-session", http.HandlerFunc(sessions.CheckSession(db)))
	protectedRouter.Handle("/users/logout", http.HandlerFunc(sessions.Logout(db)))

	// users - account settings
	protectedRouter.Handle("/users/load-account-settings", http.HandlerFunc(users_accountSettings.LoadAccountSettings(db)))
	protectedRouter.Handle("/users/save-account-settings", http.HandlerFunc(users_accountSettings.SaveAccountSettings(db)))
	protectedRouter.Handle("/users/change-password", middleware.UserRateLimiter(10, 10, 5, users_accountSettings.ChangePassword(db)))
	protectedRouter.Handle("/users/delete", http.HandlerFunc(users_accountSettings.Delete(db)))

	// requirements
	protectedRouter.Handle("/requirements/load-requirements", http.HandlerFunc(requirements_documents.LoadRequirements(db)))
	protectedRouter.Handle("/requirements/load/{idRequirement}", http.HandlerFunc(requirements_documents.LoadRequirement(db)))

	// document endpoints
	protectedRouter.Handle("/documents/load-documents/{idRequirement}", http.HandlerFunc(requirements_documents.LoadDocuments(db)))
	protectedRouter.Handle("/documents/upload", http.HandlerFunc(requirements_documents.UploadDocument(db)))
	protectedRouter.Handle("/documents/download", http.HandlerFunc(requirements_documents.DownloadDocument(db)))
	protectedRouter.Handle("/documents/delete", http.HandlerFunc(requirements_documents.DeleteDocument(db)))

	// health check endpoint
	router.Handle("/health", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK); w.Write([]byte("ok")) }))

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
