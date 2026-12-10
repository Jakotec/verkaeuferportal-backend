package users

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
	"verkaeuferportal-backend/src/database"
	"verkaeuferportal-backend/src/generic"
)

type ResetPasswordData struct {
	PasswordResetToken string `json:"passwordResetToken"`
	NewPassword        string `json:"newPassword"`
}

func ResetPassword(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		var (
			req            ResetPasswordData
			tokenExpiresAt sql.NullTime
		)

		if r.Method != http.MethodPut {
			generic.Error(w, 405, 40500, "Invalid HTTP method used: "+r.Method)
			return
		}

		// Decode JSON into Request-Struct
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			generic.Error(w, 400, 40000, "Invalid JSON data: "+err.Error())
			return
		}

		// Check if reset token exists
		columns := []string{generic.COL_USERS_PASSWORD_RESET_TOKEN_EXPIRES_AT}
		pointers := []interface{}{&tokenExpiresAt}
		conditions := map[string]interface{}{generic.COL_USERS_PASSWORD_RESET_TOKEN: req.PasswordResetToken, generic.COL_USERS_STATUS: generic.USER_STATUS_ACTIVE}
		if err := database.SelectCond(db, generic.TBL_USERS, columns, pointers, conditions); err != nil {
			generic.Error(w, 410, 41001, "Invalid password reset token")
			return
		}

		// Check reset token expiration
		if !tokenExpiresAt.Valid || time.Now().UTC().After(tokenExpiresAt.Time) {
			generic.Error(w, 410, 41001, "Reset token expired")
			return
		}

		// Hash new password
		hashedPassword, err := generic.HashPassword(req.NewPassword)
		if err != nil {
			generic.Error(w, 500, 50000, "Failed to hash new password: "+err.Error())
			return
		}

		// Update password and clear tokens
		columns = []string{generic.COL_USERS_PASSWORD_HASH, generic.COL_USERS_PASSWORD_RESET_TOKEN, generic.COL_USERS_PASSWORD_RESET_TOKEN_EXPIRES_AT}
		values := []interface{}{hashedPassword, nil, nil}
		updatedRows, err := database.UpdateCond(db, generic.TBL_USERS, columns, values, conditions)
		if err != nil {
			generic.Error(w, 500, 50000, "Update failed: "+err.Error())
			return
		}
		if updatedRows == 0 {
			generic.Error(w, 410, 41001, "Invalid password reset token")
			return
		}

		// Success response
		slog.Info("password reset")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]string{"message": "Success"})
	}
}
