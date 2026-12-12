package generic

// Organizations

const (
	ORGANIZATION_STATUS_ACTIVE    = "active"
	ORGANIZATION_STATUS_READ_ONLY = "readOnly"
	ORGANIZATION_STATUS_INACTIVE  = "inactive"
)

const (
	TBL_ORGANIZATIONS = "tbl_organizations"

	COL_ORGANIZATIONS_ID         = "id"
	COL_ORGANIZATIONS_ID_PUBLIC  = "idPublic"
	COL_ORGANIZATIONS_ID_PROJECT = "idProject"

	COL_ORGANIZATIONS_ORGANIZATION_NAME      = "organizationName"
	COL_ORGANIZATIONS_GOOGLE_DRIVE_FOLDER_ID = "googleDriveFolderId"
	COL_ORGANIZATIONS_STATUS                 = "status"

	COL_ORGANIZATIONS_CREATED_AT = "createdAt"
	COL_ORGANIZATIONS_UPDATED_AT = "updatedAt"
)

// Users

const (
	USER_STATUS_INVITED = "invited"
	USER_STATUS_ACTIVE  = "active"
)

const (
	TBL_USERS = "tbl_users"

	COL_USERS_ID              = "id"
	COL_USERS_ID_PUBLIC       = "idPublic"
	COL_USERS_ID_ORGANIZATION = "idOrganization"

	COL_USERS_STATUS                      = "status"
	COL_USERS_INVITATION_TOKEN            = "invitationToken"
	COL_USERS_INVITATION_SENT_AT          = "invitationSentAt"
	COL_USERS_INVITATION_TOKEN_EXPIRES_AT = "invitationTokenExpiresAt"

	COL_USERS_EMAIL         = "email"
	COL_USERS_PASSWORD_HASH = "passwordHash"

	COL_USERS_FIRST_NAME = "firstName"
	COL_USERS_LAST_NAME  = "lastName"
	COL_USERS_USER_NAME  = "userName"
	COL_USERS_INITIALS   = "initials"

	COL_USERS_PASSWORD_RESET_TOKEN            = "passwordResetToken"
	COL_USERS_PASSWORD_RESET_TOKEN_EXPIRES_AT = "passwordResetTokenExpiresAt"
	COL_USERS_SESSION_TOKEN                   = "sessionToken"
	COL_USERS_SESSION_TOKEN_EXPIRES_AT        = "sessionTokenExpiresAt"
	COL_USERS_LAST_LOGIN_AT                   = "lastLoginAt"

	COL_USERS_CREATED_AT = "createdAt"
	COL_USERS_UPDATED_AT = "updatedAt"
)

// Sessions

const (
	QRY_SESSIONS = "qry_session"

	COL_SESSIONS_ID              = "id"
	COL_SESSIONS_ID_USER_PUBLIC  = "idUserPublic"
	COL_SESSIONS_ID_ORGANIZATION = "idOrganization"

	COL_SESSIONS_EMAIL                    = "email"
	COL_SESSIONS_USER_STATUS              = "userStatus"
	COL_SESSIONS_SESSION_TOKEN            = "sessionToken"
	COL_SESSIONS_SESSION_TOKEN_EXPIRES_AT = "sessionTokenExpiresAt"

	COL_SESSIONS_USER_NAME = "userName"
	COL_SESSIONS_INITIALS  = "initials"

	COL_SESSIONS_ID_ORGANIZATION_PUBLIC = "idOrganizationPublic"
	COL_SESSIONS_ORGANIZATION_NAME      = "organizationName"
	COL_SESSIONS_ORGANIZATION_STATUS    = "organizationStatus"
)

// Requirements

const (
	TBL_REQUIREMENTS = "tbl_requirements"

	COL_REQUIREMENTS_ID              = "id"
	COL_REQUIREMENTS_ID_PUBLIC       = "idPublic"
	COL_REQUIREMENTS_ID_ORGANIZATION = "idOrganization"

	COL_REQUIREMENTS_GOOGLE_DRIVE_FOLDER_ID = "googleDriveFolderId"

	COL_REQUIREMENTS_SORT_ORDER    = "sortOrder"
	COL_REQUIREMENTS_DOCUMENT_TYPE = "documentType"
	COL_REQUIREMENTS_DOCUMENT_NAME = "documentName"
	COL_REQUIREMENTS_DESCRIPTION   = "description"
	COL_REQUIREMENTS_IS_REQUIRED   = "isRequired"

	COL_REQUIREMENTS_CREATED_AT = "createdAt"
	COL_REQUIREMENTS_UPDATED_AT = "updatedAt"
)

const (
	QRY_REQUIREMENTS = "qry_requirements"

	COL_QRY_REQUIREMENTS_ID              = "id"
	COL_QRY_REQUIREMENTS_ID_PUBLIC       = "idPublic"
	COL_QRY_REQUIREMENTS_ID_ORGANIZATION = "idOrganization"

	COL_QRY_REQUIREMENTS_SORT_ORDER    = "sortOrder"
	COL_QRY_REQUIREMENTS_DOCUMENT_NAME = "documentName"
	COL_QRY_REQUIREMENTS_DESCRIPTION   = "description"
	COL_QRY_REQUIREMENTS_IS_REQUIRED   = "isRequired"

	COL_QRY_REQUIREMENTS_DOCUMENT_COUNT   = "documentCount"
	COL_QRY_REQUIREMENTS_LAST_DOCUMENT_AT = "lastDocumentAt"
)

// Documents

const (
	UPLOADER_INTERNAL = "blau direkt"
	UPLOADER_EXTERNAL = "extern"
)

const (
	TBL_DOCUMENTS = "tbl_documents"

	COL_DOCUMENTS_ID             = "id"
	COL_DOCUMENTS_ID_PUBLIC      = "idPublic"
	COL_DOCUMENTS_ID_REQUIREMENT = "idRequirement"
	COL_DOCUMENTS_ID_USER        = "idUser"

	COL_DOCUMENTS_GOOGLE_DRIVE_FILE_ID = "googleDriveFileId"
	COL_DOCUMENTS_FILE_NAME            = "fileName"
	COL_DOCUMENTS_FILE_TYPE            = "fileType"
	COL_DOCUMENTS_FILE_SIZE            = "fileSize"
	COL_DOCUMENTS_UPLOADED_BY          = "uploadedBy"

	COL_DOCUMENTS_AI_STATUS = "aiStatus"
	COL_DOCUMENTS_AI_RESULT = "aiResult"

	COL_DOCUMENTS_CREATED_AT = "createdAt"
	COL_DOCUMENTS_UPDATED_AT = "updatedAt"
)
