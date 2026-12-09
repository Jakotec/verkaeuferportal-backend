package users

import (
	"database/sql"
	"time"
)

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

	EmailVerified               bool           `json:"emailVerified"`
	PasswordResetToken          sql.NullString `json:"passwordResetToken"`
	PasswordResetTokenExpiresAt sql.NullTime   `json:"passwordResetTokenExpiresAt"`
	SessionToken                sql.NullString `json:"sessionToken"`
	SessionTokenExpiresAt       sql.NullTime   `json:"sessionTokenExpiresAt"`
	LastLoginAt                 sql.NullTime   `json:"lastLoginAt"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// DTOs

type DTO struct {
	ID_Public        string `json:"id"`
	UserName         string `json:"userName"`
	Initials         string `json:"initials"`
	Email            string `json:"email"`
	Status           string `json:"status"`
	InvitationSentAt string `json:"invitationSentAt"`
}
