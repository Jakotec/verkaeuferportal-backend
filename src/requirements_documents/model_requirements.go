package requirements_documents

import (
	"database/sql"
	"time"
	"verkaeuferportal-backend/src/database"
	"verkaeuferportal-backend/src/generic"
)

func GetRequirementInternal(db *sql.DB, id int) (DBM_Requirement, error) {

	var dbm DBM_Requirement

	conditions := map[string]interface{}{generic.COL_REQUIREMENTS_ID: id}
	columns := generic.GetColumns(&dbm)
	pointers := generic.GetScanPointers(&dbm)
	if err := database.SelectCond(db, generic.TBL_REQUIREMENTS, columns, pointers, conditions); err != nil {
		return DBM_Requirement{}, err
	}

	return dbm, nil
}

func GetRequirementPublic(db *sql.DB, idPublic string) (DBM_Requirement, error) {

	var dbm DBM_Requirement

	conditions := map[string]interface{}{generic.COL_REQUIREMENTS_ID_PUBLIC: idPublic}
	columns := generic.GetColumns(&dbm)
	pointers := generic.GetScanPointers(&dbm)
	if err := database.SelectCond(db, generic.TBL_REQUIREMENTS, columns, pointers, conditions); err != nil {
		return DBM_Requirement{}, err
	}

	return dbm, nil
}

// DBM

type DBM_Requirement struct {
	ID              int    `json:"id"`
	ID_Public       string `json:"idPublic"`
	ID_Organization int    `json:"idOrganization"`

	GoogleDriveFolderID sql.NullString `json:"googleDriveFolderId"`

	SortOrder    int            `json:"sortOrder"`
	DocumentType string         `json:"documentType"`
	DocumentName string         `json:"documentName"`
	Description  sql.NullString `json:"description"`
	IsRequired   bool           `json:"isRequired"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

/* QRY */

type DBM_QRY_Requirement struct {
	ID              int    `json:"id"`
	ID_Public       string `json:"idPublic"`
	ID_Organization int    `json:"idOrganization"`

	SortOrder    int            `json:"sortOrder"`
	DocumentName string         `json:"documentName"`
	Description  sql.NullString `json:"description"`
	IsRequired   bool           `json:"isRequired"`

	DocumentCount  int          `json:"documentCount"`
	LastDocumentAt sql.NullTime `json:"lastDocumentAt"`
}

/* DTO */

type DTO_Requirement struct {
	ID_Public string `json:"id"`

	DocumentName string `json:"documentName"`
	Description  string `json:"description"`
	IsRequired   bool   `json:"isRequired"`

	DocumentCount  int    `json:"documentCount"`
	LastDocumentAt string `json:"lastDocumentAt"`
}

type DTO_RequirementDetail struct {
	DTO_Requirement
	Documents []DTO_DocumentList `json:"documents"`
}
