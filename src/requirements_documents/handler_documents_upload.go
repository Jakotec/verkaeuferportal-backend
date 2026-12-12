package requirements_documents

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"verkaeuferportal-backend/src/database"
	"verkaeuferportal-backend/src/generic"
	"verkaeuferportal-backend/src/middleware"
	"verkaeuferportal-backend/src/sessions"
)

func UploadDocument(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodPost {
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

		// Get requirement ID
		idRequirement := r.PostFormValue("idRequirement")
		if idRequirement == "" {
			generic.Error(w, 400, 40000, "Requirement ID missing or invalid")
			return
		}

		// Load requirement
		requirement, err := GetRequirementPublic(db, idRequirement)
		if err != nil {
			documentError(w, err)
			return
		}

		// Check organization
		if requirement.ID_Organization != userSession.IdOrganization {
			documentError(w, sql.ErrNoRows)
			return
		}

		// Upload document
		dbm.ID_Requirement = requirement.ID
		dbm.ID_User = sql.NullInt64{Int64: int64(userSession.IdUser), Valid: true}
		dbm.UploadedBy = generic.UPLOADER_EXTERNAL
		idDocument, err := uploadDocument(r.Context(), db, dbm, file)
		if err != nil {
			documentError(w, err)
			return
		}

		// Success response
		slog.Info("document uploaded", "idDocument", idDocument, "idUser", userSession.IdUser)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(map[string]string{"message": "Success"})
	}
}

func UploadDocumentAPI(db *sql.DB) http.HandlerFunc {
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

		// Get requirement ID
		dbm.ID_Requirement, err = strconv.Atoi(r.PostFormValue("idRequirement"))
		if err != nil || dbm.ID_Requirement <= 0 {
			generic.Error(w, 400, 40000, "Requirement ID missing or invalid")
			return
		}

		dbm.UploadedBy = generic.UPLOADER_INTERNAL

		// Upload document
		idDocument, err := uploadDocument(r.Context(), db, dbm, file)
		if err != nil {
			documentError(w, err)
			return
		}

		// Success response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(DTO_Document{ID: idDocument})
	}
}

func uploadDocument(ctx context.Context, db *sql.DB, dbm DBM_Document, content io.Reader) (int, error) {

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
