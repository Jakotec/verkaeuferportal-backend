package users

import (
	"database/sql"
	"time"
	"verkaeuferportal-backend/src/database"
	"verkaeuferportal-backend/src/generic"
)

func GetUserInternal(db *sql.DB, id int) (DBM, error) {

	var dbm DBM

	conditions := map[string]interface{}{generic.COL_USERS_ID: id}
	columns := generic.GetColumns(&dbm)
	pointers := generic.GetScanPointers(&dbm)
	if err := database.SelectCond(db, generic.TBL_USERS, columns, pointers, conditions); err != nil {
		return DBM{}, err
	}

	return dbm, nil
}

// DBM

type DBM struct {
	ID              int    `json:"id"`
	ID_Public       string `json:"idPublic"`
	ID_Organization int    `json:"idOrganization"`

	Status                   string         `json:"status"`
	InvitationToken          sql.NullString `json:"invitationToken"`
	InvitationSentAt         sql.NullTime   `json:"invitationSentAt"`
	InvitationTokenExpiresAt sql.NullTime   `json:"invitationTokenExpiresAt"`

	Email        string         `json:"email"`
	PasswordHash sql.NullString `json:"passwordHash"`

	FirstName sql.NullString `json:"firstName"`
	LastName  sql.NullString `json:"lastName"`
	UserName  sql.NullString `json:"userName"`
	Initials  sql.NullString `json:"initials"`

	PasswordResetToken          sql.NullString `json:"passwordResetToken"`
	PasswordResetTokenExpiresAt sql.NullTime   `json:"passwordResetTokenExpiresAt"`
	SessionToken                sql.NullString `json:"sessionToken"`
	SessionTokenExpiresAt       sql.NullTime   `json:"sessionTokenExpiresAt"`
	LastLoginAt                 sql.NullTime   `json:"lastLoginAt"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// DTOs

type DTO_AccountSettings struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
}
