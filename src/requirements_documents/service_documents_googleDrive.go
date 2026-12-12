package requirements_documents

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"verkaeuferportal-backend/src/database"
	"verkaeuferportal-backend/src/generic"

	"google.golang.org/api/drive/v3"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/option"
)

var errDataRoomMissing = errors.New("organization has no Google Drive folder")

func connectDrive(ctx context.Context) (*drive.Service, error) {
	return drive.NewService(ctx, option.WithScopes(drive.DriveScope), option.WithCredentialsJSON([]byte(generic.GoogleApplicationCredentials)))
}

func getRequirementFolder(ctx context.Context, db *sql.DB, service *drive.Service, idRequirement int) (string, error) {

	var (
		idOrganization int
		documentName   string
		folderID       sql.NullString
	)

	// Load requirement
	conditions := map[string]interface{}{generic.COL_REQUIREMENTS_ID: idRequirement}
	columns := []string{generic.COL_REQUIREMENTS_ID_ORGANIZATION, generic.COL_REQUIREMENTS_DOCUMENT_NAME, generic.COL_REQUIREMENTS_GOOGLE_DRIVE_FOLDER_ID}
	pointers := []interface{}{&idOrganization, &documentName, &folderID}
	if err := database.SelectCond(db, generic.TBL_REQUIREMENTS, columns, pointers, conditions); err != nil {
		return "", err
	}
	if id := strings.TrimSpace(folderID.String); id != "" {
		return id, nil
	}

	// Load organization folder
	parentID, err := database.LookupCond(db, generic.TBL_ORGANIZATIONS, generic.COL_ORGANIZATIONS_GOOGLE_DRIVE_FOLDER_ID, map[string]interface{}{generic.COL_ORGANIZATIONS_ID: idOrganization})
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(parentID) == "" {
		return "", errDataRoomMissing
	}

	// Create requirement folder
	folder, err := service.Files.Create(&drive.File{Name: documentName, Parents: []string{parentID}, MimeType: "application/vnd.google-apps.folder"}).SupportsAllDrives(true).IgnoreDefaultVisibility(true).Fields("id").Context(ctx).Do()
	if err != nil {
		return "", err
	}
	if folder.Id == "" {
		return "", errors.New("Google Drive returned no folder ID")
	}

	// Save folder
	folderColumn := generic.COL_REQUIREMENTS_GOOGLE_DRIVE_FOLDER_ID
	updateConditions := map[string]interface{}{generic.COL_REQUIREMENTS_ID: idRequirement}
	if folderID.Valid {
		updateConditions[folderColumn] = folderID.String
	} else {
		updateConditions[folderColumn+" IS"] = nil
	}

	updatedRows, err := database.UpdateCond(db, generic.TBL_REQUIREMENTS, []string{folderColumn, generic.COL_REQUIREMENTS_UPDATED_AT}, []interface{}{folder.Id, time.Now().UTC()}, updateConditions)
	if err == nil && updatedRows > 0 {
		return folder.Id, nil
	}

	// Clean up unused folder
	trashUnreferenced(ctx, db, service, generic.TBL_REQUIREMENTS, folderColumn, folder.Id)
	if err != nil {
		return "", err
	}

	id, err := database.LookupCond(db, generic.TBL_REQUIREMENTS, folderColumn, conditions)
	if err == nil && strings.TrimSpace(id) == "" {
		return "", errDocumentChanged
	}
	return id, err
}

func uploadDriveFile(ctx context.Context, db *sql.DB, service *drive.Service, dbm DBM_Document, content io.Reader) (string, error) {

	folderID, err := getRequirementFolder(ctx, db, service, dbm.ID_Requirement)
	if err != nil {
		return "", err
	}

	file, err := service.Files.Create(&drive.File{Name: dbm.FileName, Parents: []string{folderID}, MimeType: dbm.FileType.String}).SupportsAllDrives(true).IgnoreDefaultVisibility(true).Fields("id").Context(ctx).Media(content, googleapi.ContentType(dbm.FileType.String)).Do()
	if err != nil {
		return "", err
	}
	if file.Id == "" {
		return "", errors.New("Google Drive returned no file ID")
	}

	return file.Id, nil
}

func setTrashed(ctx context.Context, service *drive.Service, id string, trashed bool) error {

	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	_, err := service.Files.Update(id, &drive.File{Trashed: trashed, ForceSendFields: []string{"Trashed"}}).SupportsAllDrives(true).Fields("id").Context(ctx).Do()

	var driveErr *googleapi.Error
	if trashed && errors.As(err, &driveErr) && driveErr.Code == http.StatusNotFound {
		return nil
	}

	return err
}

func trashUnreferenced(ctx context.Context, db *sql.DB, service *drive.Service, table, column, id string) {

	count, err := database.CountCond(db, table, map[string]interface{}{column: id})
	if err != nil {
		slog.Error("could not check Google Drive reference", "id", id, "error", err)
		return
	}

	if count != 0 {
		return
	}
	if err := setTrashed(context.WithoutCancel(ctx), service, id, true); err != nil {
		slog.Error("could not remove Google Drive item", "id", id, "error", err)
	}
}

func trashAndCommit(ctx context.Context, db *sql.DB, tx *sql.Tx, service *drive.Service, dbm DBM_Document) error {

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
