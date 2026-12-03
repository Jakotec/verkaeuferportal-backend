package generic

const (
	TBL_ORGANIZATIONS                   = "tbl_organizations"
	COL_ORGANIZATIONS_ID                = "id"
	COL_ORGANIZATIONS_ORGANIZATION_NAME = "organizationName"
)

const (
	USER_STATUS_INVITED = "invited"

	TBL_USERS                             = "tbl_users"
	COL_USERS_ID                          = "id"
	COL_USERS_ID_ORGANIZATION             = "idOrganization"
	COL_USERS_STATUS                      = "status"
	COL_USERS_INVITATION_TOKEN            = "invitationToken"
	COL_USERS_INVITATION_SENT_AT          = "invitationSentAt"
	COL_USERS_INVITATION_TOKEN_EXPIRES_AT = "invitationTokenExpiresAt"
	COL_USERS_EMAIL                       = "email"
	COL_USERS_UPDATED_AT                  = "updatedAt"
)

const (
	TBL_DOCUMENTS            = "tbl_documents"
	COL_DOCUMENTS_ID_USER    = "idUser"
	COL_DOCUMENTS_UPDATED_AT = "updatedAt"
)
