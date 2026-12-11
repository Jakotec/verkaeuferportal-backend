package users_accountSettings

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"verkaeuferportal-backend/src/database"
	"verkaeuferportal-backend/src/generic"
	"verkaeuferportal-backend/src/middleware"
	"verkaeuferportal-backend/src/users"
)

func SaveAccountSettings(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		var dto users.DTO_AccountSettings

		if r.Method != http.MethodPut {
			generic.Error(w, 405, 40500, "Invalid HTTP method used: "+r.Method)
			return
		}

		// Get session from context
		userSession, ok := middleware.GetUserFromContext(r.Context())
		if !ok {
			generic.Error(w, 401, 40100, "No user session found")
			return
		}

		// Parse multipart form
		if err := r.ParseMultipartForm(32 << 10); err != nil {
			generic.Error(w, 400, 40000, "Invalid multipart form")
			return
		}

		// Read form data
		dto.FirstName = strings.TrimSpace(r.FormValue("firstName"))
		dto.LastName = strings.TrimSpace(r.FormValue("lastName"))
		if dto.FirstName == "" || dto.LastName == "" {
			generic.Error(w, 400, 40000, "First name and last name cannot be empty")
			return
		}

		// Update user data
		columns := []string{generic.COL_USERS_FIRST_NAME, generic.COL_USERS_LAST_NAME}
		values := []interface{}{dto.FirstName, dto.LastName}
		conditions := map[string]interface{}{generic.COL_USERS_ID: userSession.IdUser}
		updatedRows, err := database.UpdateCond(db, generic.TBL_USERS, columns, values, conditions)
		if err != nil || updatedRows == 0 {
			generic.Error(w, 500, 50000, "Update failed")
			return
		}

		// Success response
		slog.Info("core data updated", "idUser", userSession.IdUser)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]string{"message": "Success"})
	}
}
