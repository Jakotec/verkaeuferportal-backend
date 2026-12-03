package organizations_settings

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
	"verkaeuferportal-backend/src/database"
	"verkaeuferportal-backend/src/generic"
	"verkaeuferportal-backend/src/sessions"
)

type DeleteUserRequest struct {
	IDUser int `json:"idUser"`
}

func DeleteUser(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		var req DeleteUserRequest

		if r.Method != http.MethodDelete {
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

		// Clear user references
		columns := []string{generic.COL_DOCUMENTS_ID_USER, generic.COL_DOCUMENTS_UPDATED_AT}
		values := []interface{}{nil, time.Now().UTC()}
		referenceConditions := map[string]interface{}{generic.COL_DOCUMENTS_ID_USER: req.IDUser}
		if _, err := database.UpdateCondTx(tx, generic.TBL_DOCUMENTS, columns, values, referenceConditions); err != nil {
			generic.Error(w, 500, 50000, "Failed to clear user references: "+err.Error())
			return
		}

		// Delete user from database
		deleteConditions := map[string]interface{}{generic.COL_USERS_ID: req.IDUser}
		deletedRows, err := database.DeleteCondTx(tx, generic.TBL_USERS, deleteConditions)
		if err != nil {
			generic.Error(w, 500, 50000, "User deletion failed: "+err.Error())
			return
		}
		if deletedRows == 0 {
			generic.Error(w, 404, 40400, "User not found")
			return
		}
		if err := tx.Commit(); err != nil {
			generic.Error(w, 500, 50000, "Failed to delete user: "+err.Error())
			return
		}

		// Success response
		slog.Info("user deleted", "idDeletedUser", req.IDUser)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]string{"message": "Success"})
	}
}
