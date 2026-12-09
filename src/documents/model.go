package documents

import (
	"database/sql"
	"time"
	"verkaeuferportal-backend/src/database"
	"verkaeuferportal-backend/src/generic"
)

func GetDocumentInternal(db *sql.DB, id int) (DBM, error) {

	var dbm DBM

	conditions := map[string]interface{}{generic.COL_DOCUMENTS_ID: id}
	columns := generic.GetColumns(&dbm)
	pointers := generic.GetScanPointers(&dbm)
	if err := database.SelectCond(db, generic.TBL_DOCUMENTS, columns, pointers, conditions); err != nil {
		return DBM{}, err
	}

	return dbm, nil
}

// DBM

type DBM struct {
	ID             int           `json:"id"`
	ID_Public      string        `json:"idPublic"`
	ID_Requirement int           `json:"idRequirement"`
	ID_User        sql.NullInt64 `json:"idUser"`

	GoogleDriveFileID string         `json:"googleDriveFileId"`
	FileName          string         `json:"fileName"`
	FileType          sql.NullString `json:"fileType"`
	FileSize          sql.NullInt64  `json:"fileSize"`
	UploadedBy        string         `json:"uploadedBy"`
	AIStatus          sql.NullString `json:"aiStatus"`
	AIResult          sql.NullString `json:"aiResult"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// DTOs

type DTO struct {
	ID int `json:"idDocument"`
}
