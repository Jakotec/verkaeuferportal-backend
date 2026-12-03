package organizations_settings

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/mail"
	"strings"
	"time"
	"verkaeuferportal-backend/src/database"
	"verkaeuferportal-backend/src/generic"
	"verkaeuferportal-backend/src/sessions"
)

const invitationTokenValidity = 7 * 24 * time.Hour

type InviteUserRequest struct {
	IDOrganization int    `json:"idOrganization"`
	Email          string `json:"email"`
}

func InviteUser(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		var req InviteUserRequest

		if r.Method != http.MethodPost {
			generic.Error(w, 405, 40500, "Invalid HTTP method used: "+r.Method)
			return
		}

		// Authenticate user
		err, code, errCode := sessions.AuthenticateAPISession(r)
		if err != nil {
			generic.Error(w, code, errCode, err.Error())
			return
		}

		// Decode JSON into DTO
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			generic.Error(w, 400, 40000, "Invalid JSON data: "+err.Error())
			return
		}
		if req.IDOrganization <= 0 {
			generic.Error(w, 400, 40000, "Organization ID missing or invalid")
			return
		}
		req.Email = strings.TrimSpace(strings.ToLower(req.Email))
		address, err := mail.ParseAddress(req.Email)
		if err != nil || address.Address != req.Email || len(req.Email) > 254 {
			generic.Error(w, 400, 40000, "Invalid email address")
			return
		}

		// Retrieve organization data
		var organizationName sql.NullString
		conditions := map[string]interface{}{generic.COL_ORGANIZATIONS_ID: req.IDOrganization}
		columns := []string{generic.COL_ORGANIZATIONS_ORGANIZATION_NAME}
		err = database.SelectCond(db, generic.TBL_ORGANIZATIONS, columns, []interface{}{&organizationName}, conditions)
		if errors.Is(err, sql.ErrNoRows) {
			generic.Error(w, 404, 40400, "Organization not found")
			return
		}
		if err != nil {
			generic.Error(w, 500, 50000, "Failed to retrieve organization data: "+err.Error())
			return
		}

		tx, err := db.Begin()
		if err != nil {
			generic.Error(w, 500, 50000, "Failed to begin transaction: "+err.Error())
			return
		}
		defer tx.Rollback()

		// Check email and hold the lock until the invitation is saved
		var userCount int
		query := "SELECT COUNT(*) FROM " + generic.TBL_USERS + " WITH (UPDLOCK, HOLDLOCK) WHERE " + generic.COL_USERS_EMAIL + " = @p1"
		if err := tx.QueryRow(query, req.Email).Scan(&userCount); err != nil {
			generic.Error(w, 500, 50000, "Failed to check email: "+err.Error())
			return
		}
		if userCount > 0 {
			generic.Error(w, 409, 40902, "E-Mail already exists")
			return
		}

		// Generate invitation token
		invitationToken, err := generic.GenerateToken(32)
		if err != nil {
			generic.Error(w, 500, 50000, "Failed to generate invitation token: "+err.Error())
			return
		}
		invitationSentAt := time.Now().UTC()
		invitationTokenExpiresAt := invitationSentAt.Add(invitationTokenValidity)

		// Create user in DB
		userColumns := []string{generic.COL_USERS_EMAIL, generic.COL_USERS_ID_ORGANIZATION, generic.COL_USERS_STATUS,
			generic.COL_USERS_INVITATION_TOKEN, generic.COL_USERS_INVITATION_SENT_AT, generic.COL_USERS_INVITATION_TOKEN_EXPIRES_AT}
		userValues := []interface{}{req.Email, req.IDOrganization, generic.USER_STATUS_INVITED, invitationToken, invitationSentAt, invitationTokenExpiresAt}
		idUser, _, err := database.Insert(tx, generic.TBL_USERS, userColumns, userValues)
		if err != nil {
			generic.Error(w, 500, 50000, "Failed to create invited user in DB: "+err.Error())
			return
		}

		// Send invitation email
		if err := sendUserInvitationEmail(req.Email, invitationToken, organizationName.String); err != nil {
			generic.Error(w, 500, 50000, "Failed to send user invitation email: "+err.Error())
			return
		}
		if err := tx.Commit(); err != nil {
			generic.Error(w, 500, 50000, "Failed to save invitation: "+err.Error())
			return
		}

		// Success response
		slog.Info("user invited", "idUser", idUser, "idOrganization", req.IDOrganization)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(map[string]string{"message": "Success"})
	}
}
