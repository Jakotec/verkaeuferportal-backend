package users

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

		var (
			req     InviteUserRequest
			dbmUser DBM
		)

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
		conditions := map[string]interface{}{generic.COL_ORGANIZATIONS_ID: req.IDOrganization}
		organizationName, err := database.LookupCond(db, generic.TBL_ORGANIZATIONS, generic.COL_ORGANIZATIONS_ORGANIZATION_NAME, conditions)
		if errors.Is(err, sql.ErrNoRows) {
			generic.Error(w, 404, 40400, "Organization not found")
			return
		}
		if err != nil {
			generic.Error(w, 500, 50000, "Failed to retrieve organization data: "+err.Error())
			return
		}

		// Check whether the email already exists
		emailConditions := map[string]interface{}{generic.COL_USERS_EMAIL: req.Email}
		userCount, err := database.CountCond(db, generic.TBL_USERS, emailConditions)
		if err != nil {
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

		// Set user values
		dbmUser = DBM{
			Email:                    req.Email,
			ID_Organization:          req.IDOrganization,
			Status:                   generic.USER_STATUS_INVITED,
			InvitationToken:          sql.NullString{String: invitationToken, Valid: true},
			InvitationSentAt:         sql.NullTime{Time: invitationSentAt, Valid: true},
			InvitationTokenExpiresAt: sql.NullTime{Time: invitationSentAt.Add(invitationTokenValidity), Valid: true},
		}

		// Create user in DB
		userColumns := []string{generic.COL_USERS_EMAIL, generic.COL_USERS_ID_ORGANIZATION, generic.COL_USERS_STATUS, generic.COL_USERS_INVITATION_TOKEN, generic.COL_USERS_INVITATION_SENT_AT, generic.COL_USERS_INVITATION_TOKEN_EXPIRES_AT}
		userValues := generic.GetValues(&dbmUser, userColumns)
		idUser, _, err := database.Insert(db, generic.TBL_USERS, userColumns, userValues)
		if err != nil {
			generic.Error(w, 500, 50000, "Failed to create invited user in DB: "+err.Error())
			return
		}

		// Send invitation email
		if err := sendUserInvitationEmail(req.Email, invitationToken, organizationName); err != nil {
			deleteConditions := map[string]interface{}{generic.COL_USERS_ID: idUser, generic.COL_USERS_STATUS: generic.USER_STATUS_INVITED, generic.COL_USERS_INVITATION_TOKEN: invitationToken}
			if _, deleteErr := database.DeleteCond(db, generic.TBL_USERS, deleteConditions); deleteErr != nil {
				slog.Error("failed to delete unsent invitation", "idUser", idUser, "error", deleteErr)
			}
			generic.Error(w, 500, 50000, "Failed to send user invitation email: "+err.Error())
			return
		}

		// Success response
		slog.Info("user invited", "idUser", idUser, "idOrganization", req.IDOrganization)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(map[string]string{"message": "Success"})
	}
}
