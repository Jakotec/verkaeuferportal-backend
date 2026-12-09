package documents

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
	"verkaeuferportal-backend/src/sessions"
)

func Download(db *sql.DB) http.HandlerFunc {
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
		dbm, response, err := OpenDocument(r.Context(), db, idDocument)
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
			slog.Error("failed to send document", "idDocument", idDocument, "error", err)
		}
	}
}

func OpenDocument(ctx context.Context, db *sql.DB, idDocument int) (DBM, *http.Response, error) {

	dbm, err := GetDocumentInternal(db, idDocument)
	if err != nil {
		return DBM{}, nil, err
	}
	service, err := connectDrive(ctx)
	if err != nil {
		return DBM{}, nil, err
	}
	response, err := service.Files.Get(dbm.GoogleDriveFileID).SupportsAllDrives(true).Context(ctx).Download()
	if err != nil {
		return DBM{}, nil, fmt.Errorf("failed to open Google Drive file: %w", err)
	}
	return dbm, response, nil
}
