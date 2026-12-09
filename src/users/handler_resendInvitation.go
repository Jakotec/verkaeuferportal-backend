package users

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

		var (
			req     ResendUserInvitationRequest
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
		if req.IDUser <= 0 {
			generic.Error(w, 400, 40000, "User ID missing or invalid")
			return
		}

		// Read user from database
		conditions := map[string]interface{}{generic.COL_USERS_ID: req.IDUser}
		columns := []string{generic.COL_USERS_EMAIL, generic.COL_USERS_STATUS, generic.COL_USERS_ID_ORGANIZATION}
		pointers := []interface{}{&dbmUser.Email, &dbmUser.Status, &dbmUser.ID_Organization}
		err = database.SelectCond(db, generic.TBL_USERS, columns, pointers, conditions)
		if errors.Is(err, sql.ErrNoRows) {
			generic.Error(w, 404, 40400, "User not found")
			return
		}
		if err != nil {
			generic.Error(w, 500, 50000, "Failed to retrieve user: "+err.Error())
			return
		}
		if dbmUser.Status != generic.USER_STATUS_INVITED {
			generic.Error(w, 409, 40900, "User is not invited")
			return
		}

		// Retrieve organization data
		organizationConditions := map[string]interface{}{generic.COL_ORGANIZATIONS_ID: dbmUser.ID_Organization}
		organizationName, err := database.LookupCond(db, generic.TBL_ORGANIZATIONS, generic.COL_ORGANIZATIONS_ORGANIZATION_NAME, organizationConditions)
		if errors.Is(err, sql.ErrNoRows) {
			generic.Error(w, 404, 40400, "Organization not found")
			return
		}
		if err != nil {
			generic.Error(w, 500, 50000, "Failed to retrieve organization data: "+err.Error())
			return
		}

		// Generate invitation token
		invitationToken, err := generic.GenerateToken(32)
		if err != nil {
			generic.Error(w, 500, 50000, "Failed to generate invitation token: "+err.Error())
			return
		}
		invitationSentAt := time.Now().UTC()
		dbmUser.InvitationSentAt = sql.NullTime{Time: invitationSentAt, Valid: true}
		dbmUser.InvitationToken = sql.NullString{String: invitationToken, Valid: true}
		dbmUser.InvitationTokenExpiresAt = sql.NullTime{Time: invitationSentAt.Add(invitationTokenValidity), Valid: true}
		dbmUser.UpdatedAt = invitationSentAt

		// Send before replacing the previous invitation token
		if err := sendUserInvitationEmail(dbmUser.Email, invitationToken, organizationName); err != nil {
			generic.Error(w, 500, 50000, "Failed to send user invitation email: "+err.Error())
			return
		}

		// Save invitation data
		updateColumns := []string{generic.COL_USERS_INVITATION_SENT_AT, generic.COL_USERS_INVITATION_TOKEN, generic.COL_USERS_INVITATION_TOKEN_EXPIRES_AT, generic.COL_USERS_UPDATED_AT}
		updateValues := generic.GetValues(&dbmUser, updateColumns)
		updateConditions := map[string]interface{}{generic.COL_USERS_ID: req.IDUser, generic.COL_USERS_EMAIL: dbmUser.Email, generic.COL_USERS_STATUS: generic.USER_STATUS_INVITED}
		updatedRows, err := database.UpdateCond(db, generic.TBL_USERS, updateColumns, updateValues, updateConditions)
		if err != nil {
			generic.Error(w, 500, 50000, "Failed to update invitation token: "+err.Error())
			return
		}

		if updatedRows == 0 {
			generic.Error(w, 409, 40900, "User is no longer invited")
			return
		}

		// Success response
		slog.Info("user invitation resent", "idUser", req.IDUser)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]string{"message": "Success"})
	}
}
