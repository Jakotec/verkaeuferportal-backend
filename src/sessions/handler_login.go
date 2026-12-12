package sessions

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"mime"
	"net/http"
	"strings"
	"time"
	"verkaeuferportal-backend/src/database"
	"verkaeuferportal-backend/src/generic"

	"golang.org/x/crypto/bcrypt"
)

type LoginRequest struct {
	Email          string `json:"email"`
	Password       string `json:"password"`
	TurnstileToken string `json:"turnstileToken"`
}

func Login(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		var (
			req          LoginRequest
			idUser       int
			status       string
			passwordHash sql.NullString
		)

		if r.Method != http.MethodPost {
			generic.Error(w, 405, 40500, "Invalid HTTP method used: "+r.Method)
			return
		}

		// Decode JSON into Request-Struct
		if contentType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || contentType != "application/json" {
			generic.Error(w, 400, 40000, "Invalid JSON content type")
			return
		}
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
		columns := []string{generic.COL_USERS_ID, generic.COL_USERS_STATUS, generic.COL_USERS_PASSWORD_HASH}
		pointers := []interface{}{&idUser, &status, &passwordHash}
		conditions := map[string]interface{}{generic.COL_USERS_EMAIL: req.Email}
		err := database.SelectCond(db, generic.TBL_USERS, columns, pointers, conditions)
		if err != nil {
			generic.Error(w, 401, 40101, fmt.Sprintf("Login attempt failed for email %s: %v", req.Email, err.Error()))
			return
		}

		// Check if account is active
		if status != generic.USER_STATUS_ACTIVE {
			generic.Error(w, 401, 40102, fmt.Sprintf("Account for email %s is not active", req.Email))
			return
		}

		// Check password
		if err := bcrypt.CompareHashAndPassword([]byte(passwordHash.String), []byte(req.Password)); err != nil {
			generic.Error(w, 401, 40101, fmt.Sprintf("Incorrect password for email %s", req.Email))
			return
		}

		// Load session data
		dbm, err := GetSessionInternal(db, idUser)
		if err != nil {
			generic.Error(w, 500, 50000, "Failed to retrieve session: "+err.Error())
			return
		}

		// Check organization status
		if dbm.OrganizationStatus.String != generic.ORGANIZATION_STATUS_ACTIVE && dbm.OrganizationStatus.String != generic.ORGANIZATION_STATUS_READ_ONLY {
			generic.Error(w, 403, 40302, "Organization access is blocked")
			return
		}

		// Create session
		conditions = map[string]interface{}{
			generic.COL_USERS_ID: idUser, generic.COL_USERS_EMAIL: req.Email,
			generic.COL_USERS_STATUS: status, generic.COL_USERS_PASSWORD_HASH: passwordHash.String,
		}
		w.Header().Set("Cache-Control", "no-store")
		if err := createSession(db, w, conditions); err != nil {
			if err == sql.ErrNoRows {
				generic.Error(w, 410, 41004, "Login data changed")
			} else {
				generic.Error(w, 500, 50000, err.Error())
			}
			return
		}

		slog.Info("user logged in", "idUser", idUser)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]interface{}{"message": "Login successful"})
	}
}

func createSession(db *sql.DB, w http.ResponseWriter, conditions map[string]interface{}) error {
	sessionToken, err := generic.GenerateToken(64)
	if err != nil {
		return fmt.Errorf("failed to generate session token: %w", err)
	}

	now := time.Now().UTC()
	expiresAt := now.Add(time.Duration(generic.SessionDurationDefault) * 24 * time.Hour)

	columns := []string{generic.COL_USERS_SESSION_TOKEN, generic.COL_USERS_SESSION_TOKEN_EXPIRES_AT, generic.COL_USERS_LAST_LOGIN_AT}
	values := []interface{}{sessionToken, expiresAt, now}
	updatedRows, err := database.UpdateCond(db, generic.TBL_USERS, columns, values, conditions)
	if err != nil {
		return fmt.Errorf("failed to store session token: %w", err)
	}
	if updatedRows != 1 {
		return sql.ErrNoRows
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    sessionToken,
		Expires:  expiresAt,
		Path:     "/",
		HttpOnly: true,
		Secure:   generic.Secure,
		SameSite: generic.CookieSameSite,
	})

	return nil
}
