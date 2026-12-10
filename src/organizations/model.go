package organizations

import (
	"database/sql"
	"time"
	"verkaeuferportal-backend/src/database"
	"verkaeuferportal-backend/src/generic"
)

func GetOrganizationInternal(db *sql.DB, idOrganization int) (DBM, error) {

	var dbm DBM

	conditions := map[string]interface{}{generic.COL_ORGANIZATIONS_ID: idOrganization}
	columns := generic.GetColumns(&dbm)
	pointers := generic.GetScanPointers(&dbm)
	if err := database.SelectCond(db, generic.TBL_ORGANIZATIONS, columns, pointers, conditions); err != nil {
		return DBM{}, err
	}

	return dbm, nil
}

// DBM
type DBM struct {
	ID         int    `json:"id"`
	ID_Public  string `json:"idPublic"`
	ID_Project int    `json:"idProject"`

	OrganizationName    sql.NullString `json:"organizationName"`
	GoogleDriveFolderID sql.NullString `json:"googleDriveFolderId"`
	Status              string         `json:"status"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// DTOs
type DTO struct {
	ID_Public string `json:"id"`

	OrganizationName string `json:"organizationName"`
	Status           string `json:"status"`
}
