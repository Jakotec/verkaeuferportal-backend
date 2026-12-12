package requirements_documents

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"verkaeuferportal-backend/src/database"
	"verkaeuferportal-backend/src/generic"
	"verkaeuferportal-backend/src/middleware"

	"github.com/gorilla/mux"
)

func LoadRequirement(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		var (
			dbm DBM_QRY_Requirement
			dto DTO_RequirementDetail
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

		// Get path parameter
		id := mux.Vars(r)["idRequirement"]
		if id == "" {
			generic.Error(w, 400, 40000, "Missing idRequirement in request URL")
			return
		}

		// Load requirement
		columns := generic.GetColumns(&dbm)
		pointers := generic.GetScanPointers(&dbm)
		conditions := map[string]interface{}{generic.COL_QRY_REQUIREMENTS_ID_PUBLIC: id, generic.COL_QRY_REQUIREMENTS_ID_ORGANIZATION: userSession.IdOrganization, generic.COL_QRY_REQUIREMENTS_IS_REQUIRED: true}
		err := database.SelectCond(db, generic.QRY_REQUIREMENTS, columns, pointers, conditions)
		if errors.Is(err, sql.ErrNoRows) {
			generic.Error(w, 404, 40400, "Requirement not found")
			return
		}
		if err != nil {
			generic.Error(w, 500, 50000, "Failed to load requirement: "+err.Error())
			return
		}
		generic.ToDTO(&dbm, &dto.DTO_Requirement)

		// Load documents
		dto.Documents, err = GetRequirementDocuments(db, dbm.ID)
		if err != nil {
			generic.Error(w, 500, 50000, "Failed to load documents: "+err.Error())
			return
		}

		// Success response
		slog.Info("requirement loaded", "idUser", userSession.IdUser, "idRequirement", id)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(dto)
	}
}
