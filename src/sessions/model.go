package sessions

import (
	"database/sql"
	"verkaeuferportal-backend/src/database"
	"verkaeuferportal-backend/src/generic"
)

func GetSessionInternal(db *sql.DB, idUser int) (DBM, error) {

	var dbm DBM

	columns := generic.GetColumns(&dbm)
	pointers := generic.GetScanPointers(&dbm)
	condition := map[string]interface{}{generic.COL_SESSIONS_ID: idUser}
	if err := database.SelectCond(db, generic.QRY_SESSIONS, columns, pointers, condition); err != nil {
		return DBM{}, err
	}

	return dbm, nil
}

/* QRY */

type DBM struct {
	ID              int    `json:"id"`
	ID_UserPublic   string `json:"idUserPublic"`
	ID_Organization int    `json:"idOrganization"`

	Email    string         `json:"email"`
	UserName sql.NullString `json:"userName"`
	Initials sql.NullString `json:"initials"`

	ID_OrganizationPublic sql.NullString `json:"idOrganizationPublic"`
	OrganizationName      sql.NullString `json:"organizationName"`
	OrganizationStatus    sql.NullString `json:"organizationStatus"`
}

/* DTO */

type DTO struct {
	ID_UserPublic string `json:"idUser"`

	Email    string `json:"email"`
	UserName string `json:"userName"`
	Initials string `json:"initials"`

	ID_OrganizationPublic string `json:"idOrganization"`
	OrganizationName      string `json:"organizationName"`
	OrganizationStatus    string `json:"organizationStatus"`
}
