package documents

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"mime/multipart"
	"net/http"
	"strings"
	"unicode/utf16"
	"verkaeuferportal-backend/src/database"
	"verkaeuferportal-backend/src/generic"

	"google.golang.org/api/drive/v3"
	"google.golang.org/api/googleapi"
)

var errDocumentChanged = errors.New("document or requirement changed")

func readUpload(w http.ResponseWriter, r *http.Request) (DBM, multipart.File, error, int, int) {

	maxSize := generic.MaxFileSizeMB << 20
	r.Body = http.MaxBytesReader(w, r.Body, maxSize+(1<<20))

	if err := r.ParseMultipartForm(32 << 20); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return DBM{}, nil, err, 413, 41300
		}
		return DBM{}, nil, fmt.Errorf("invalid file upload: %v", err), 400, 40000
	}

	// Validate file
	files := r.MultipartForm.File["file"]
	if len(files) != 1 {
		return DBM{}, nil, errors.New("expected one file"), 400, 40000
	}

	header := files[0]
	if header.Size > maxSize {
		return DBM{}, nil, &http.MaxBytesError{Limit: maxSize}, 413, 41300
	}
	if strings.TrimSpace(header.Filename) == "" || len(utf16.Encode([]rune(header.Filename))) > 255 {
		return DBM{}, nil, errors.New("invalid file name"), 400, 40000
	}

	// Get file type
	contentType, _, err := mime.ParseMediaType(header.Header.Get("Content-Type"))
	if err != nil || len(contentType) > 255 || strings.HasPrefix(contentType, "application/vnd.google-apps.") {
		contentType = "application/octet-stream"
	}

	file, err := header.Open()
	if err != nil {
		return DBM{}, nil, err, 500, 50000
	}

	dbm := DBM{
		FileName: header.Filename,
		FileType: sql.NullString{String: contentType, Valid: true},
		FileSize: sql.NullInt64{Int64: header.Size, Valid: true},
	}

	return dbm, file, nil, 0, 0
}

func trashAndCommit(ctx context.Context, db *sql.DB, tx *sql.Tx, service *drive.Service, dbm DBM) error {

	// Trash original file and commit
	err := setTrashed(ctx, service, dbm.GoogleDriveFileID, true)
	if err == nil {
		err = tx.Commit()
		if err == nil {
			return nil
		}

		conditions := map[string]interface{}{generic.COL_DOCUMENTS_ID: dbm.ID, generic.COL_DOCUMENTS_GOOGLE_DRIVE_FILE_ID: dbm.GoogleDriveFileID}
		count, checkErr := database.CountCond(db, generic.TBL_DOCUMENTS, conditions)
		if checkErr != nil {
			slog.Error("could not verify document change", "idDocument", dbm.ID, "error", checkErr)
			return err
		}
		if count == 0 {
			return err
		}
	}

	// Restore original file
	if restoreErr := setTrashed(context.WithoutCancel(ctx), service, dbm.GoogleDriveFileID, false); restoreErr != nil {
		slog.Error("could not restore Google Drive file", "idDocument", dbm.ID, "error", restoreErr)
	}

	return err
}

func documentError(w http.ResponseWriter, err error) {

	var driveErr *googleapi.Error

	switch {
	case errors.Is(err, sql.ErrNoRows), errors.As(err, &driveErr) && driveErr.Code == http.StatusNotFound:
		generic.Error(w, 404, 40400, err.Error())
	case errors.Is(err, errDataRoomMissing), errors.Is(err, errDocumentChanged):
		generic.Error(w, 409, 40900, err.Error())
	default:
		generic.Error(w, 500, 50000, err.Error())
	}
}
