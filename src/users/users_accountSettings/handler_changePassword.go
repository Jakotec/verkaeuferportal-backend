package users_accountSettings

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"verkaeuferportal-backend/src/database"
	"verkaeuferportal-backend/src/generic"
	"verkaeuferportal-backend/src/middleware"

	"golang.org/x/crypto/bcrypt"
)

// Change password

type ChangePasswordRequestStruct struct {
	OldPassword string `json:"oldPassword"`
	NewPassword string `json:"newPassword"`
}

func ChangePassword(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		var (
			passwordHash sql.NullString
			req          ChangePasswordRequestStruct
		)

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

		// Decode JSON into DTO
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			generic.Error(w, 400, 40000, "Invalid JSON data: "+err.Error())
			return
		}

		if req.NewPassword == "" {
			generic.Error(w, 400, 40000, "New password missing")
			return
		}

		// Read user data
		columns := []string{generic.COL_USERS_PASSWORD_HASH}
		pointers := []interface{}{&passwordHash}
		conditions := map[string]interface{}{generic.COL_USERS_ID: userSession.IdUser}
		err := database.SelectCond(db, generic.TBL_USERS, columns, pointers, conditions)
		if err != nil {
			generic.Error(w, 500, 50000, "Failed to retrieve user data: "+err.Error())
			return
		}

		// Validate old password
		if err := bcrypt.CompareHashAndPassword([]byte(passwordHash.String), []byte(req.OldPassword)); err != nil {
			generic.Error(w, 401, 40103, "Incorrect old password")
			return
		}

		if req.NewPassword == req.OldPassword {
			generic.Error(w, 409, 40906, "New password must be different from old password")
			return
		}

		// Hash new password
		hashedPassword, err := generic.HashPassword(req.NewPassword)
		if err != nil {
			generic.Error(w, 500, 50000, "Failed to hash password: "+err.Error())
			return
		}

		// Update password in database
		values := []interface{}{hashedPassword}
		conditions[generic.COL_USERS_PASSWORD_HASH] = passwordHash.String
		updatedRows, err := database.UpdateCond(db, generic.TBL_USERS, columns, values, conditions)
		if err != nil {
			generic.Error(w, 500, 50000, "Update failed: "+err.Error())
			return
		}

		if updatedRows == 0 {
			generic.Error(w, 404, 40400, "Resource not found")
			return
		}

		// Success response
		slog.Info("password updated", "idUser", userSession.IdUser)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]string{"message": "Success"})
	}
}
