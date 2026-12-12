package requirements_documents

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"time"
	"verkaeuferportal-backend/src/database"
	"verkaeuferportal-backend/src/generic"
	"verkaeuferportal-backend/src/sessions"
)

func ReplaceDocumentAPI(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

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

		// Read file
		dbm, file, err, code, errCode := readUpload(w, r)
		if r.MultipartForm != nil {
			defer r.MultipartForm.RemoveAll()
		}
		if err != nil {
			generic.Error(w, code, errCode, err.Error())
			return
		}
		defer file.Close()

		// Get document ID
		idDocument, err := strconv.Atoi(r.PostFormValue("idDocument"))
		if err != nil || idDocument <= 0 {
			generic.Error(w, 400, 40000, "Document ID missing or invalid")
			return
		}

		dbm.UploadedBy = generic.UPLOADER_INTERNAL

		// Replace document
		if err := ReplaceDocument(r.Context(), db, idDocument, dbm, file); err != nil {
			documentError(w, err)
			return
		}

		// Success response
		slog.Info("document replaced", "idDocument", idDocument)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]string{"message": "Success"})
	}
}

func ReplaceDocument(ctx context.Context, db *sql.DB, idDocument int, replacement DBM_Document, content io.Reader) error {

	// Load document
	dbm, err := GetDocumentInternal(db, idDocument)
	if err != nil {
		return err
	}

	service, err := connectDrive(ctx)
	if err != nil {
		return err
	}

	// Upload new file
	replacement.ID_Requirement = dbm.ID_Requirement
	replacement.GoogleDriveFileID, err = uploadDriveFile(ctx, db, service, replacement, content)
	if err != nil {
		return err
	}

	// Clean up new file if replacement fails
	saved := false
	defer func() {
		if !saved {
			trashUnreferenced(ctx, db, service, generic.TBL_DOCUMENTS, generic.COL_DOCUMENTS_GOOGLE_DRIVE_FILE_ID, replacement.GoogleDriveFileID)
		}
	}()

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Reset AI result
	replacement.AIStatus = sql.NullString{}
	replacement.AIResult = sql.NullString{}
	replacement.UpdatedAt = time.Now().UTC()
	replacement.CreatedAt = replacement.UpdatedAt

	// Update document in DB
	columns := []string{generic.COL_DOCUMENTS_GOOGLE_DRIVE_FILE_ID, generic.COL_DOCUMENTS_FILE_NAME, generic.COL_DOCUMENTS_FILE_TYPE, generic.COL_DOCUMENTS_FILE_SIZE,
		generic.COL_DOCUMENTS_ID_USER, generic.COL_DOCUMENTS_UPLOADED_BY, generic.COL_DOCUMENTS_AI_STATUS, generic.COL_DOCUMENTS_AI_RESULT, generic.COL_DOCUMENTS_UPDATED_AT, generic.COL_DOCUMENTS_CREATED_AT}
	values := generic.GetValues(&replacement, columns)
	conditions := map[string]interface{}{generic.COL_DOCUMENTS_ID: idDocument, generic.COL_DOCUMENTS_GOOGLE_DRIVE_FILE_ID: dbm.GoogleDriveFileID}
	updatedRows, err := database.UpdateCondTx(tx, generic.TBL_DOCUMENTS, columns, values, conditions)
	if err != nil {
		return err
	}
	if updatedRows == 0 {
		return errDocumentChanged
	}

	// Delete original file from Google Drive
	if err := trashAndCommit(ctx, db, tx, service, dbm); err != nil {
		return err
	}

	saved = true
	return nil
}
