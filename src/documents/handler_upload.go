package documents

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"strconv"
	"verkaeuferportal-backend/src/database"
	"verkaeuferportal-backend/src/generic"
	"verkaeuferportal-backend/src/sessions"
)

func Upload(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		var (
			dbm  DBM
			dto  DTO
			file multipart.File
		)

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
		dbm, file, err, code, errCode = readUpload(w, r)
		if r.MultipartForm != nil {
			defer r.MultipartForm.RemoveAll()
		}
		if err != nil {
			generic.Error(w, code, errCode, err.Error())
			return
		}
		defer file.Close()

		// Get requirement ID
		dbm.ID_Requirement, err = strconv.Atoi(r.PostFormValue("idRequirement"))
		if err != nil || dbm.ID_Requirement <= 0 {
			generic.Error(w, 400, 40000, "Requirement ID missing or invalid")
			return
		}
		dbm.UploadedBy = generic.UPLOADER_INTERNAL

		// Upload document
		dto.ID, err = UploadDocument(r.Context(), db, dbm, file)
		if err != nil {
			documentError(w, err)
			return
		}

		// Success response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(dto)
	}
}

func UploadDocument(ctx context.Context, db *sql.DB, dbm DBM, content io.Reader) (int, error) {

	service, err := connectDrive(ctx)
	if err != nil {
		return 0, err
	}

	// Upload file
	dbm.GoogleDriveFileID, err = uploadDriveFile(ctx, db, service, dbm, content)
	if err != nil {
		return 0, err
	}

	// Create document in DB
	columns := []string{generic.COL_DOCUMENTS_ID_REQUIREMENT, generic.COL_DOCUMENTS_ID_USER, generic.COL_DOCUMENTS_GOOGLE_DRIVE_FILE_ID,
		generic.COL_DOCUMENTS_FILE_NAME, generic.COL_DOCUMENTS_FILE_TYPE, generic.COL_DOCUMENTS_FILE_SIZE, generic.COL_DOCUMENTS_UPLOADED_BY}

	values := generic.GetValues(&dbm, columns)

	id, _, err := database.Insert(db, generic.TBL_DOCUMENTS, columns, values)
	if err != nil {
		trashUnreferenced(ctx, db, service, generic.TBL_DOCUMENTS, generic.COL_DOCUMENTS_GOOGLE_DRIVE_FILE_ID, dbm.GoogleDriveFileID)
		return 0, err
	}
	return id, nil
}
