package requirements_documents

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"verkaeuferportal-backend/src/database"
	"verkaeuferportal-backend/src/generic"
	"verkaeuferportal-backend/src/middleware"

	"github.com/gorilla/mux"
)

func LoadDocuments(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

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

		// Get requirement ID
		idRequirement := mux.Vars(r)["idRequirement"]
		if idRequirement == "" {
			generic.Error(w, 400, 40000, "Requirement ID missing or invalid")
			return
		}

		// Load requirement
		requirement, err := GetRequirementPublic(db, idRequirement)
		if err != nil {
			documentError(w, err)
			return
		}

		// Check organization
		if requirement.ID_Organization != userSession.IdOrganization {
			documentError(w, sql.ErrNoRows)
			return
		}

		// Load documents
		dtos, err := GetRequirementDocuments(db, requirement.ID)
		if err != nil {
			documentError(w, err)
			return
		}

		// Success response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(dtos)
	}
}

func GetRequirementDocuments(db *sql.DB, idRequirement int) ([]DTO_DocumentList, error) {

	var (
		list []DBM_DocumentList
		dbm  DBM_DocumentList
	)

	// Load documents
	columns := generic.GetColumns(&dbm)
	conditions := map[string]interface{}{generic.COL_DOCUMENTS_ID_REQUIREMENT: idRequirement}
	orderBy := generic.COL_DOCUMENTS_CREATED_AT + " DESC, " + generic.COL_DOCUMENTS_ID + " DESC"
	if err := database.SelectRowsCond(db, generic.TBL_DOCUMENTS, columns, &list, conditions, orderBy, 0, 0); err != nil {
		return nil, err
	}

	dtos := make([]DTO_DocumentList, 0, len(list))
	for _, row := range list {
		var dto DTO_DocumentList
		generic.ToDTO(&row, &dto)
		dtos = append(dtos, dto)
	}

	return dtos, nil
}
