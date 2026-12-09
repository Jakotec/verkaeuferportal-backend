package generic

// Organizations

const (
	TBL_ORGANIZATIONS = "tbl_organizations"

	COL_ORGANIZATIONS_ID = "id"

	COL_ORGANIZATIONS_ORGANIZATION_NAME      = "organizationName"
	COL_ORGANIZATIONS_GOOGLE_DRIVE_FOLDER_ID = "googleDriveFolderId"

	COL_ORGANIZATIONS_CREATED_AT = "createdAt"
	COL_ORGANIZATIONS_UPDATED_AT = "updatedAt"
)

// Users

const (
	USER_STATUS_INVITED = "invited"
)

const (
	TBL_USERS = "tbl_users"

	COL_USERS_ID              = "id"
	COL_USERS_ID_ORGANIZATION = "idOrganization"

	COL_USERS_STATUS                      = "status"
	COL_USERS_INVITATION_TOKEN            = "invitationToken"
	COL_USERS_INVITATION_SENT_AT          = "invitationSentAt"
	COL_USERS_INVITATION_TOKEN_EXPIRES_AT = "invitationTokenExpiresAt"
	COL_USERS_EMAIL                       = "email"

	COL_USERS_CREATED_AT = "createdAt"
	COL_USERS_UPDATED_AT = "updatedAt"
)

// Requirements

const (
	TBL_REQUIREMENTS = "tbl_requirements"

	COL_REQUIREMENTS_ID              = "id"
	COL_REQUIREMENTS_ID_ORGANIZATION = "idOrganization"

	COL_REQUIREMENTS_DOCUMENT_NAME          = "documentName"
	COL_REQUIREMENTS_GOOGLE_DRIVE_FOLDER_ID = "googleDriveFolderId"

	COL_REQUIREMENTS_CREATED_AT = "createdAt"
	COL_REQUIREMENTS_UPDATED_AT = "updatedAt"
)

// Documents

const (
	UPLOADER_INTERNAL = "blau direkt"
	UPLOADER_EXTERNAL = "extern"
)

const (
	TBL_DOCUMENTS = "tbl_documents"

	COL_DOCUMENTS_ID             = "id"
	COL_DOCUMENTS_ID_REQUIREMENT = "idRequirement"
	COL_DOCUMENTS_ID_USER        = "idUser"

	COL_DOCUMENTS_GOOGLE_DRIVE_FILE_ID = "googleDriveFileId"
	COL_DOCUMENTS_FILE_NAME            = "fileName"
	COL_DOCUMENTS_FILE_TYPE            = "fileType"
	COL_DOCUMENTS_FILE_SIZE            = "fileSize"
	COL_DOCUMENTS_UPLOADED_BY          = "uploadedBy"
	COL_DOCUMENTS_AI_STATUS            = "aiStatus"
	COL_DOCUMENTS_AI_RESULT            = "aiResult"

	COL_DOCUMENTS_CREATED_AT = "createdAt"
	COL_DOCUMENTS_UPDATED_AT = "updatedAt"
)
