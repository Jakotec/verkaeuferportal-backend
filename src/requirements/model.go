package requirements

import (
	"database/sql"
	"time"
)

// DBM
type DBM struct {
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
