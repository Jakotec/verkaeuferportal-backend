package sessions

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"verkaeuferportal-backend/src/generic"
	"verkaeuferportal-backend/src/middleware"
)

func CheckSession(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		var (
			dbm DBM
			dto DTO
		)

		if r.Method != http.MethodGet {
			generic.Error(w, 405, 40500, "Invalid HTTP method used: "+r.Method)
			return
		}

		// Get session from context
		userSession, ok := middleware.GetUserFromContext(r.Context())
		if !ok {
			generic.Error(w, 401, 40100, "No user session found in context")
			return
		}

		// Get user data from DB
		dbm, err := GetSessionInternal(db, userSession.IdUser)
		if err != nil {
			generic.Error(w, 500, 50000, "Failed to retrieve session: "+err.Error())
			return
		}
		generic.ToDTO(&dbm, &dto)

		// Success response
		slog.Debug("session valid", "idUser", dbm.ID)

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": "Success",
			"idUser":  dto.ID_UserPublic,

			generic.COL_SESSIONS_EMAIL:     dto.Email,
			generic.COL_SESSIONS_USER_NAME: dto.UserName,
			generic.COL_SESSIONS_INITIALS:  dto.Initials,

			"idOrganization":                         dto.ID_OrganizationPublic,
			generic.COL_SESSIONS_ORGANIZATION_NAME:   dto.OrganizationName,
			generic.COL_SESSIONS_ORGANIZATION_STATUS: dto.OrganizationStatus,
		})
	}
}
