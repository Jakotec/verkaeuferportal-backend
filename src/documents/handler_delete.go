package documents

import (
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
	"verkaeuferportal-backend/src/database"
	"verkaeuferportal-backend/src/generic"
	"verkaeuferportal-backend/src/sessions"
)

type DeleteDocumentRequest struct {
	IDDocument int `json:"idDocument"`
}

func Delete(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		var req DeleteDocumentRequest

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
		if req.IDDocument <= 0 {
			generic.Error(w, 400, 40000, "Document ID missing or invalid")
			return
		}

		// Delete document
		if err := DeleteDocument(r.Context(), db, req.IDDocument); err != nil {
			documentError(w, err)
			return
		}

		// Success response
		slog.Info("document deleted", "idDocument", req.IDDocument)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]string{"message": "Success"})
	}
}

func DeleteDocument(ctx context.Context, db *sql.DB, idDocument int) error {

	// Load document
	dbm, err := GetDocumentInternal(db, idDocument)
	if err != nil {
		return err
	}

	service, err := connectDrive(ctx)
	if err != nil {
		return err
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Delete document from DB
	conditions := map[string]interface{}{generic.COL_DOCUMENTS_ID: idDocument, generic.COL_DOCUMENTS_GOOGLE_DRIVE_FILE_ID: dbm.GoogleDriveFileID}
	deletedRows, err := database.DeleteCondTx(tx, generic.TBL_DOCUMENTS, conditions)
	if err != nil {
		return err
	}
	if deletedRows == 0 {
		return errDocumentChanged
	}

	// Delete file from Google Drive
	if err := trashAndCommit(ctx, db, tx, service, dbm); err != nil {
		return err
	}

	// Load requirement folder
	var folderID sql.NullString
	conditions = map[string]interface{}{generic.COL_REQUIREMENTS_ID: dbm.ID_Requirement}
	err = database.SelectCond(db, generic.TBL_REQUIREMENTS, []string{generic.COL_REQUIREMENTS_GOOGLE_DRIVE_FOLDER_ID}, []interface{}{&folderID}, conditions)
	if err != nil {
		slog.Error("failed to load requirement folder", "error", err)
		return nil
	}
	if folderID.String == "" {
		return nil
	}

	// Check folder content
	files, err := service.Files.List().Q("'" + folderID.String + "' in parents and trashed = false").SupportsAllDrives(true).IncludeItemsFromAllDrives(true).PageSize(1).Fields("files(id),nextPageToken,incompleteSearch").Context(ctx).Do()
	if err != nil {
		slog.Error("failed to check requirement folder", "error", err)
		return nil
	}
	if len(files.Files) > 0 || files.NextPageToken != "" || files.IncompleteSearch {
		return nil
	}

	// Delete empty folder
	if err := setTrashed(ctx, service, folderID.String, true); err != nil {
		slog.Error("failed to delete requirement folder", "error", err)
		return nil
	}

	// Clear folder ID
	conditions[generic.COL_REQUIREMENTS_GOOGLE_DRIVE_FOLDER_ID] = folderID.String
	columns := []string{generic.COL_REQUIREMENTS_GOOGLE_DRIVE_FOLDER_ID, generic.COL_REQUIREMENTS_UPDATED_AT}
	values := []interface{}{nil, time.Now().UTC()}
	if _, err := database.UpdateCond(db, generic.TBL_REQUIREMENTS, columns, values, conditions); err != nil {
		slog.Error("failed to clear requirement folder", "error", err)
		if restoreErr := setTrashed(context.WithoutCancel(ctx), service, folderID.String, false); restoreErr != nil {
			slog.Error("failed to restore requirement folder", "error", restoreErr)
		}
	}

	return nil
}
