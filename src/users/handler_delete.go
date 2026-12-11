package users

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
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

		// Delete user
		err = DeleteUserInternal(db, req.IDUser)
		if errors.Is(err, sql.ErrNoRows) {
			generic.Error(w, 404, 40400, "User not found")
			return
		}
		if err != nil {
			generic.Error(w, 500, 50000, err.Error())
			return
		}

		// Success response
		slog.Info("user deleted", "idDeletedUser", req.IDUser)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]string{"message": "Success"})
	}
}

func DeleteUserInternal(db *sql.DB, idUser int) error {

	// Load user
	user, err := GetUserInternal(db, idUser)
	if err != nil {
		return err
	}

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("Failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Clear user references
	columns := []string{generic.COL_DOCUMENTS_ID_USER, generic.COL_DOCUMENTS_UPDATED_AT}
	values := []interface{}{nil, time.Now().UTC()}
	referenceConditions := map[string]interface{}{generic.COL_DOCUMENTS_ID_USER: user.ID}
	if _, err := database.UpdateCondTx(tx, generic.TBL_DOCUMENTS, columns, values, referenceConditions); err != nil {
		return fmt.Errorf("Failed to clear user references: %w", err)
	}

	// Delete user from database
	deleteConditions := map[string]interface{}{generic.COL_USERS_ID: user.ID}
	deletedRows, err := database.DeleteCondTx(tx, generic.TBL_USERS, deleteConditions)
	if err != nil {
		return fmt.Errorf("User deletion failed: %w", err)
	}
	if deletedRows == 0 {
		return sql.ErrNoRows
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("Failed to delete user: %w", err)
	}

	// Send email notification
	if err := sendDeletionEmail(user.Email, user.FirstName.String, user.LastName.String); err != nil {
		slog.Error("Failed to send deletion email", "idUser", user.ID, "error", err)
	}

	return nil
}
