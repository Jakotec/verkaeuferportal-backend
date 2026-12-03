package organizations_settings

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"
	"verkaeuferportal-backend/src/database"
	"verkaeuferportal-backend/src/generic"
	"verkaeuferportal-backend/src/sessions"
)

type ResendUserInvitationRequest struct {
	IDUser int `json:"idUser"`
}

func ResendUserInvitation(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		var req ResendUserInvitationRequest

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
		if req.IDUser <= 0 {
			generic.Error(w, 400, 40000, "User ID missing or invalid")
			return
		}

		tx, err := db.Begin()
		if err != nil {
			generic.Error(w, 500, 50000, "Failed to begin transaction: "+err.Error())
			return
		}
		defer tx.Rollback()

		// Read user and organization from database
		var email, status string
		var organizationName sql.NullString
		err = tx.QueryRow(`
			SELECT u.email, u.status, o.organizationName
			FROM tbl_users AS u WITH (UPDLOCK)
			INNER JOIN tbl_organizations AS o ON o.id = u.idOrganization
			WHERE u.id = @p1`, req.IDUser).Scan(&email, &status, &organizationName)
		if errors.Is(err, sql.ErrNoRows) {
			generic.Error(w, 404, 40400, "User not found")
			return
		}
		if err != nil {
			generic.Error(w, 500, 50000, "Failed to retrieve user: "+err.Error())
			return
		}
		if status != generic.USER_STATUS_INVITED {
			generic.Error(w, 409, 40900, "User is not invited")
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

		// Save invitation data
		updateColumns := []string{generic.COL_USERS_INVITATION_SENT_AT, generic.COL_USERS_INVITATION_TOKEN,
			generic.COL_USERS_INVITATION_TOKEN_EXPIRES_AT, generic.COL_USERS_UPDATED_AT}
		updateValues := []interface{}{invitationSentAt, invitationToken, invitationTokenExpiresAt, invitationSentAt}
		updateConditions := map[string]interface{}{generic.COL_USERS_ID: req.IDUser, generic.COL_USERS_STATUS: generic.USER_STATUS_INVITED}
		updatedRows, err := database.UpdateCondTx(tx, generic.TBL_USERS, updateColumns, updateValues, updateConditions)
		if err != nil {
			generic.Error(w, 500, 50000, "Failed to update invitation token: "+err.Error())
			return
		}
		if updatedRows == 0 {
			generic.Error(w, 409, 40900, "User is no longer invited")
			return
		}

		// Send invitation email
		if err := sendUserInvitationEmail(email, invitationToken, organizationName.String); err != nil {
			generic.Error(w, 500, 50000, "Failed to send user invitation email: "+err.Error())
			return
		}
		if err := tx.Commit(); err != nil {
			generic.Error(w, 500, 50000, "Failed to save invitation: "+err.Error())
			return
		}

		// Success response
		slog.Info("user invitation resent", "idUser", req.IDUser)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]string{"message": "Success"})
	}
}
