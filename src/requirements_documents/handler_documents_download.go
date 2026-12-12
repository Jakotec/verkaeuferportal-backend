package requirements_documents

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strconv"
	"verkaeuferportal-backend/src/generic"
	"verkaeuferportal-backend/src/middleware"
	"verkaeuferportal-backend/src/sessions"
)

func DownloadDocument(db *sql.DB) http.HandlerFunc {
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

		// Get document ID
		idDocument := r.URL.Query().Get("idDocument")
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

		// Send document
		w.Header().Set("Access-Control-Expose-Headers", "Content-Disposition")
		sendDocument(r.Context(), w, dbm)
	}
}

func DownloadDocumentAPI(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodGet {
			generic.Error(w, 405, 40500, "Invalid HTTP method used: "+r.Method)
			return
		}

		// Authenticate user
		err, code, errCode := sessions.AuthenticateAPISession(r)
		if err != nil {
			generic.Error(w, code, errCode, err.Error())
			return
		}

		// Get document ID
		idDocument, err := strconv.Atoi(r.URL.Query().Get("idDocument"))
		if err != nil || idDocument <= 0 {
			generic.Error(w, 400, 40000, "Document ID missing or invalid")
			return
		}

		// Load document
		dbm, err := GetDocumentInternal(db, idDocument)
		if err != nil {
			documentError(w, err)
			return
		}

		// Send document
		sendDocument(r.Context(), w, dbm)
	}
}

func sendDocument(ctx context.Context, w http.ResponseWriter, dbm DBM_Document) {

	// Open document
	response, err := OpenDocument(ctx, dbm)
	if err != nil {
		documentError(w, err)
		return
	}
	defer response.Body.Close()

	// Send document
	fileType := dbm.FileType.String
	if fileType == "" {
		fileType = "application/octet-stream"
	}

	w.Header().Set("Content-Type", fileType)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": dbm.FileName}))
	w.Header().Set("Cache-Control", "no-store")
	if response.ContentLength >= 0 {
		w.Header().Set("Content-Length", strconv.FormatInt(response.ContentLength, 10))
	}
	if _, err := io.Copy(w, response.Body); err != nil {
		slog.Error("failed to send document", "idDocument", dbm.ID, "error", err)
	}
}

func OpenDocument(ctx context.Context, dbm DBM_Document) (*http.Response, error) {

	service, err := connectDrive(ctx)
	if err != nil {
		return nil, err
	}

	response, err := service.Files.Get(dbm.GoogleDriveFileID).SupportsAllDrives(true).Context(ctx).Download()
	if err != nil {
		return nil, fmt.Errorf("failed to open Google Drive file: %w", err)
	}

	return response, nil
}
