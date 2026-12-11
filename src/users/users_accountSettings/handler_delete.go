package users_accountSettings

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"verkaeuferportal-backend/src/generic"
	"verkaeuferportal-backend/src/middleware"
	"verkaeuferportal-backend/src/users"
)

type DeleteRequest struct {
	Email string `json:"email"`
}

func Delete(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		var req DeleteRequest

		if r.Method != http.MethodDelete {
			generic.Error(w, 405, 40500, "Invalid HTTP method used: "+r.Method)
			return
		}

		// Get session from context
		userSession, ok := middleware.GetUserFromContext(r.Context())
		if !ok {
			generic.Error(w, 401, 40100, "No user session found")
			return
		}

		// Retrieve user data
		user, err := users.GetUserInternal(db, userSession.IdUser)
		if err != nil {
			generic.Error(w, 500, 50000, "Failed to retrieve user data: "+err.Error())
			return
		}

		// Decode JSON into DTO
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			generic.Error(w, 400, 40000, "Invalid JSON data: "+err.Error())
			return
		}

		// Check confirmation email
		if !strings.EqualFold(strings.TrimSpace(req.Email), strings.TrimSpace(user.Email)) {
			generic.Error(w, 400, 40000, "Invalid confirmation email")
			return
		}

		// Delete user
		err = users.DeleteUserInternal(db, user.ID)
		if errors.Is(err, sql.ErrNoRows) {
			generic.Error(w, 404, 40400, "User not found")
			return
		}
		if err != nil {
			generic.Error(w, 500, 50000, err.Error())
			return
		}

		// Success response
		slog.Info("account deleted", "idUser", userSession.IdUser)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]string{"message": "Success"})
	}
}
