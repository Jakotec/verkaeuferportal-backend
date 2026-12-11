package users_accountSettings

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"verkaeuferportal-backend/src/generic"
	"verkaeuferportal-backend/src/middleware"
	"verkaeuferportal-backend/src/users"
)

func LoadAccountSettings(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		var dto users.DTO_AccountSettings

		if r.Method != http.MethodGet {
			generic.Error(w, 405, 40500, "Invalid HTTP method used: "+r.Method)
			return
		}

		// Get session from context
		userSession, ok := middleware.GetUserFromContext(r.Context())
		if !ok {
			generic.Error(w, 401, 40100, "No user session found")
			return
		}

		// Read user settings from database
		dbm, err := users.GetUserInternal(db, userSession.IdUser)
		if err != nil {
			generic.Error(w, 500, 50000, "Failed to retrieve user data: "+err.Error())
			return
		}
		generic.ToDTO(&dbm, &dto)

		// Success response
		slog.Info("account settings loaded", "idUser", userSession.IdUser)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(dto)
	}
}
