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

type AcceptInvitationRequest struct {
	InvitationToken string `json:"invitationToken"`
	FirstName       string `json:"firstName"`
	LastName        string `json:"lastName"`
	Password        string `json:"password"`
	TurnstileToken  string `json:"turnstileToken"`
}

func AcceptInvitation(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		var (
			dbmUser DBM
			req     AcceptInvitationRequest
		)

		if r.Method != http.MethodPost {
			generic.Error(w, 405, 40500, "Invalid HTTP method used: "+r.Method)
			return
		}

		// Decode JSON into DTO
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			generic.Error(w, 400, 40000, "Invalid JSON data: "+err.Error())
			return
		}

		// Validate Turnstile
		if err := generic.ValidateTurnstile(req.TurnstileToken); err != nil {
			generic.Error(w, 403, 40301, "Turnstile validation failed: "+err.Error())
			return
		}

		if req.InvitationToken == "" {
			generic.Error(w, 400, 40000, "Invitation token missing")
			return
		}

		// Retrieve invited user
		conditions := map[string]interface{}{generic.COL_USERS_INVITATION_TOKEN: req.InvitationToken, generic.COL_USERS_STATUS: generic.USER_STATUS_INVITED}
		columns := generic.GetColumns(&dbmUser)
		pointers := generic.GetScanPointers(&dbmUser)
		if err := database.SelectCond(db, generic.TBL_USERS, columns, pointers, conditions); err != nil {
			generic.Error(w, 410, 41002, "Invalid invitation token")
			return
		}

		// Check invitation token expiration
		if !dbmUser.InvitationTokenExpiresAt.Valid || time.Now().UTC().After(dbmUser.InvitationTokenExpiresAt.Time) {
			generic.Error(w, 410, 41002, "Invitation token expired")
			return
		}

		// Hash password
		hashedPassword, err := generic.HashPassword(req.Password)
		if err != nil {
			generic.Error(w, 500, 50000, "Failed to hash password: "+err.Error())
			return
		}

		// Set user values
		dbmUser.Status = generic.USER_STATUS_ACTIVE
		dbmUser.FirstName = sql.NullString{String: req.FirstName, Valid: true}
		dbmUser.LastName = sql.NullString{String: req.LastName, Valid: true}
		dbmUser.PasswordHash = sql.NullString{String: hashedPassword, Valid: true}
		dbmUser.InvitationToken = sql.NullString{}
		dbmUser.InvitationTokenExpiresAt = sql.NullTime{}
		dbmUser.UpdatedAt = time.Now().UTC()

		// Update user in DB
		userColumns := []string{generic.COL_USERS_STATUS, generic.COL_USERS_FIRST_NAME, generic.COL_USERS_LAST_NAME, generic.COL_USERS_PASSWORD_HASH,
			generic.COL_USERS_INVITATION_TOKEN, generic.COL_USERS_INVITATION_TOKEN_EXPIRES_AT, generic.COL_USERS_UPDATED_AT}

		userValues := generic.GetValues(&dbmUser, userColumns)
		conditions = map[string]interface{}{generic.COL_USERS_ID: dbmUser.ID, generic.COL_USERS_STATUS: generic.USER_STATUS_INVITED, generic.COL_USERS_INVITATION_TOKEN: req.InvitationToken}
		updatedRows, err := database.UpdateCond(db, generic.TBL_USERS, userColumns, userValues, conditions)
		if err != nil {
			generic.Error(w, 500, 50000, "Failed to accept invitation: "+err.Error())
			return
		}
		if updatedRows == 0 {
			generic.Error(w, 410, 41002, "Invalid invitation token")
			return
		}

		// Success response
		slog.Info("invitation accepted", "idUser", dbmUser.ID, "idOrganization", dbmUser.ID_Organization)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]interface{}{"message": "Success"})
	}
}
