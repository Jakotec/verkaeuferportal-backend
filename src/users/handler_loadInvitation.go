package users

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"
	"verkaeuferportal-backend/src/database"
	"verkaeuferportal-backend/src/generic"
	"verkaeuferportal-backend/src/organizations"
)

type LoadInvitationResponse struct {
	Email            string `json:"email"`
	OrganizationName string `json:"organizationName"`
}

func LoadInvitation(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		var (
			dbmUser DBM
			resp    LoadInvitationResponse
		)

		if r.Method != http.MethodGet {
			generic.Error(w, 405, 40500, "Invalid HTTP method used: "+r.Method)
			return
		}

		invitationToken := r.URL.Query().Get("invitationToken")
		if invitationToken == "" {
			generic.Error(w, 400, 40000, "Invitation token missing")
			return
		}

		// Retrieve invited user
		conditions := map[string]interface{}{generic.COL_USERS_INVITATION_TOKEN: invitationToken, generic.COL_USERS_STATUS: generic.USER_STATUS_INVITED}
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

		// Retrieve organization data
		organization, err := organizations.GetOrganizationInternal(db, dbmUser.ID_Organization)
		if err != nil {
			generic.Error(w, 500, 50000, "Failed to retrieve organization data: "+err.Error())
			return
		}

		resp.Email = dbmUser.Email
		resp.OrganizationName = organization.OrganizationName.String

		// Success response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(resp)
	}
}
