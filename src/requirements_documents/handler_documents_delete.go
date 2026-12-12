package requirements_documents

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"time"
	"verkaeuferportal-backend/src/database"
	"verkaeuferportal-backend/src/generic"
	"verkaeuferportal-backend/src/middleware"
	"verkaeuferportal-backend/src/sessions"

	"google.golang.org/api/drive/v3"
)

type DeleteDocumentRequest struct {
	IDDocument json.RawMessage `json:"idDocument"`
}

func DeleteDocument(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodDelete {
			generic.Error(w, 405, 40500, "Invalid HTTP method used: "+r.Method)
			return
		}

		// Get session from context
		userSession, ok := middleware.GetUserFromContext(r.Context())
		if !ok {
			generic.Error(w, 401, 40100, "No user session found")
			return
		}

		// Check organization status
		if userSession.OrganizationStatus != generic.ORGANIZATION_STATUS_ACTIVE {
			generic.Error(w, 403, 40300, "Organization is read-only")
			return
		}

		// Decode document ID
		var idDocument string
		if err := decodeDeleteDocumentRequest(r.Body, &idDocument); err != nil {
			generic.Error(w, 400, 40000, "Invalid JSON data: "+err.Error())
			return
		}
		if idDocument == "" {
			generic.Error(w, 400, 40000, "Document ID missing or invalid")
			return
		}

		// Load document
		dbm, err := GetDocumentPublic(db, idDocument)
		if err != nil {
			documentError(w, err)
			return
		}

		// Load requirement
		requirement, err := GetRequirementInternal(db, dbm.ID_Requirement)
		if err != nil {
			documentError(w, err)
			return
		}

		// Check organization
		if requirement.ID_Organization != userSession.IdOrganization {
			documentError(w, sql.ErrNoRows)
			return
		}

		// Delete document
		if err := deleteDocument(r.Context(), db, dbm); err != nil {
			documentError(w, err)
			return
		}

		// Success response
		slog.Info("document deleted", "idDocument", dbm.ID)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]string{"message": "Success"})
	}
}

func DeleteDocumentAPI(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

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

		// Decode document ID
		var idDocument int
		if err := decodeDeleteDocumentRequest(r.Body, &idDocument); err != nil {
			generic.Error(w, 400, 40000, "Invalid JSON data: "+err.Error())
			return
		}
		if idDocument <= 0 {
			generic.Error(w, 400, 40000, "Document ID missing or invalid")
			return
		}

		// Load document
		dbm, err := GetDocumentInternal(db, idDocument)
		if err != nil {
			documentError(w, err)
			return
		}

		// Delete document
		if err := deleteDocument(r.Context(), db, dbm); err != nil {
			documentError(w, err)
			return
		}

		// Success response
		slog.Info("document deleted", "idDocument", dbm.ID)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]string{"message": "Success"})
	}
}

func decodeDeleteDocumentRequest(body io.Reader, idDocument any) error {
	var req DeleteDocumentRequest
	if err := json.NewDecoder(body).Decode(&req); err != nil {
		return err
	}
	if req.IDDocument != nil {
		return json.Unmarshal(req.IDDocument, idDocument)
	}
	return nil
}

func deleteDocument(ctx context.Context, db *sql.DB, dbm DBM_Document) error {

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
	conditions := map[string]interface{}{generic.COL_DOCUMENTS_ID: dbm.ID, generic.COL_DOCUMENTS_GOOGLE_DRIVE_FILE_ID: dbm.GoogleDriveFileID}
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

	// Remove requirement folder if empty
	deleteEmptyRequirementFolder(ctx, db, service, dbm.ID_Requirement)

	return nil
}

func deleteEmptyRequirementFolder(ctx context.Context, db *sql.DB, service *drive.Service, idRequirement int) {

	// Load requirement folder
	var folderID sql.NullString
	conditions := map[string]interface{}{generic.COL_REQUIREMENTS_ID: idRequirement}
	err := database.SelectCond(db, generic.TBL_REQUIREMENTS, []string{generic.COL_REQUIREMENTS_GOOGLE_DRIVE_FOLDER_ID}, []interface{}{&folderID}, conditions)
	if err != nil {
		slog.Error("failed to load requirement folder", "error", err)
		return
	}
	if folderID.String == "" {
		return
	}

	// Check folder content
	files, err := service.Files.List().Q("'" + folderID.String + "' in parents and trashed = false").SupportsAllDrives(true).IncludeItemsFromAllDrives(true).PageSize(1).Fields("files(id),nextPageToken,incompleteSearch").Context(ctx).Do()
	if err != nil {
		slog.Error("failed to check requirement folder", "error", err)
		return
	}
	if len(files.Files) > 0 || files.NextPageToken != "" || files.IncompleteSearch {
		return
	}

	// Delete empty folder
	if err := setTrashed(ctx, service, folderID.String, true); err != nil {
		slog.Error("failed to delete requirement folder", "error", err)
		return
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
}
