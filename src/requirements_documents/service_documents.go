package requirements_documents

import (
	"database/sql"
	"errors"
	"fmt"
	"mime"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
	"unicode/utf16"
	"verkaeuferportal-backend/src/generic"

	"google.golang.org/api/googleapi"
)

var errDocumentChanged = errors.New("document or requirement changed")

func readUpload(w http.ResponseWriter, r *http.Request) (DBM_Document, multipart.File, error, int, int) {

	maxSize := generic.MaxFileSizeMB << 20
	r.Body = http.MaxBytesReader(w, r.Body, maxSize+(1<<20))

	if err := r.ParseMultipartForm(32 << 20); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return DBM_Document{}, nil, err, 413, 41300
		}
		return DBM_Document{}, nil, fmt.Errorf("invalid file upload: %v", err), 400, 40000
	}

	// Validate file
	files := r.MultipartForm.File["file"]
	if len(files) != 1 {
		return DBM_Document{}, nil, errors.New("expected one file"), 400, 40000
	}

	header := files[0]
	switch strings.ToLower(filepath.Ext(header.Filename)) {
	case ".exe", ".com", ".scr", ".pif", ".msi", ".msp", ".msix",
		".bat", ".cmd", ".ps1", ".psm1", ".vbs", ".vbe", ".js", ".jse", ".wsf", ".wsh",
		".lnk", ".url", ".hta", ".dll", ".sys", ".reg":
		return DBM_Document{}, nil, errors.New("invalid file extension"), 400, 40000
	}
	if header.Size > maxSize {
		return DBM_Document{}, nil, &http.MaxBytesError{Limit: maxSize}, 413, 41300
	}
	if strings.TrimSpace(header.Filename) == "" || len(utf16.Encode([]rune(header.Filename))) > 255 {
		return DBM_Document{}, nil, errors.New("invalid file name"), 400, 40000
	}

	// Get file type
	contentType, _, err := mime.ParseMediaType(header.Header.Get("Content-Type"))
	if err != nil || len(contentType) > 255 || strings.HasPrefix(contentType, "application/vnd.google-apps.") {
		contentType = "application/octet-stream"
	}

	file, err := header.Open()
	if err != nil {
		return DBM_Document{}, nil, err, 500, 50000
	}

	dbm := DBM_Document{
		FileName: header.Filename,
		FileType: sql.NullString{String: contentType, Valid: true},
		FileSize: sql.NullInt64{Int64: header.Size, Valid: true},
	}

	return dbm, file, nil, 0, 0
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
