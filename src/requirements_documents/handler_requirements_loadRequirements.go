package requirements_documents

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"verkaeuferportal-backend/src/database"
	"verkaeuferportal-backend/src/generic"
	"verkaeuferportal-backend/src/middleware"
)

func LoadRequirements(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		var (
			list []DBM_QRY_Requirement
			dbm  DBM_QRY_Requirement
		)

		if r.Method != http.MethodGet {
			generic.Error(w, 405, 40500, "Invalid HTTP method used: "+r.Method)
			return
		}

		// Get session from context
		userSession, ok := middleware.GetUserFromContext(r.Context())
		if !ok {
			generic.Error(w, 401, 40100, "No user session found")
			return
		}

		// Load requirements
		columns := generic.GetColumns(&dbm)
		conditions := map[string]interface{}{generic.COL_QRY_REQUIREMENTS_ID_ORGANIZATION: userSession.IdOrganization, generic.COL_QRY_REQUIREMENTS_IS_REQUIRED: true}
		orderBy := generic.COL_QRY_REQUIREMENTS_SORT_ORDER + " ASC, " + generic.COL_QRY_REQUIREMENTS_ID + " ASC"
		if err := database.SelectRowsCond(db, generic.QRY_REQUIREMENTS, columns, &list, conditions, orderBy, 0, 0); err != nil {
			generic.Error(w, 500, 50000, "Failed to load requirements: "+err.Error())
			return
		}

		requirements := make([]DTO_Requirement, 0, len(list))
		for _, row := range list {
			var dto DTO_Requirement
			generic.ToDTO(&row, &dto)
			requirements = append(requirements, dto)
		}

		// Success response
		slog.Info("requirements loaded", "idUser", userSession.IdUser, "requirements", len(requirements))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(requirements)
	}
}
