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

	SortOrder    int    `json:"sortOrder"`
	DocumentType string `json:"documentType"`
	DocumentName string `json:"documentName"`
	IsRequired   bool   `json:"isRequired"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
