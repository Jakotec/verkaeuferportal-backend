package users

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"verkaeuferportal-backend/src/database"
	"verkaeuferportal-backend/src/generic"
)

type ForgotPasswordRequest struct {
	Email          string `json:"email"`
	TurnstileToken string `json:"turnstileToken"`
}

func ResetPasswordRequest(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		var (
			dbmUser DBM
			req     ForgotPasswordRequest
		)

		if r.Method != http.MethodPost {
			generic.Error(w, 405, 40500, "Invalid HTTP method used: "+r.Method)
			return
		}

		// Decode JSON into Request-Struct
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			generic.Error(w, 400, 40000, "Invalid JSON data: "+err.Error())
			return
		}
		req.Email = strings.TrimSpace(strings.ToLower(req.Email))

		// Validate Turnstile
		if err := generic.ValidateTurnstile(req.TurnstileToken); err != nil {
			generic.Error(w, 403, 40301, "Turnstile validation failed: "+err.Error())
			return
		}

		// Read user data
		columns := generic.GetColumns(&dbmUser)
		pointers := generic.GetScanPointers(&dbmUser)
		conditions := map[string]interface{}{generic.COL_USERS_EMAIL: req.Email, generic.COL_USERS_STATUS: generic.USER_STATUS_ACTIVE}
		if err := database.SelectCond(db, generic.TBL_USERS, columns, pointers, conditions); err != nil {
			slog.Info("password reset user lookup failed", "error", err)
			w.WriteHeader(200)
			json.NewEncoder(w).Encode(map[string]string{"message": "If this email exists, a reset link has been sent."})
			return
		}

		// Generate reset token
		token, err := generic.GenerateToken(32)
		if err != nil {
			generic.Error(w, 500, 50000, "Failed to generate reset token: "+err.Error())
			return
		}
		expiresAt := time.Now().UTC().Add(30 * time.Minute)

		// Update reset token in DB
		columns = []string{generic.COL_USERS_PASSWORD_RESET_TOKEN, generic.COL_USERS_PASSWORD_RESET_TOKEN_EXPIRES_AT}
		values := []interface{}{token, expiresAt}
		conditions[generic.COL_USERS_ID] = dbmUser.ID
		updatedRows, err := database.UpdateCond(db, generic.TBL_USERS, columns, values, conditions)
		if err != nil {
			generic.Error(w, 500, 50000, "Update failed: "+err.Error())
			return
		}
		if updatedRows == 0 {
			generic.Error(w, 404, 40400, "Resource not found")
			return
		}

		// Send reset email
		slog.Info("sending reset password email", "email", req.Email)
		if err := sendResetPasswordEmail(dbmUser.Email, dbmUser.FirstName.String, dbmUser.LastName.String, token); err != nil {
			generic.Error(w, 500, 50000, "Failed to send reset password email: "+err.Error())
			return
		}

		// Success response
		slog.Info("password reset email sent", "email", req.Email)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]string{"message": "Success"})
	}
}
