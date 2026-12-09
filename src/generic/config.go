package generic

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

var (
	Production bool
	Secure     bool

	FrontendServer  string
	FrontendPort    string
	FrontendBaseURL string

	BackendServer  string
	BackendPort    string
	BackendBaseURL string

	DBserver   string
	DBport     int
	DBdatabase string
	DBIdUser   string
	DBpassword string

	AkquiseToolAPIKey string

	PostmarkServerToken   string
	PostmarkFromEmail     string
	PostmarkMessageStream string

	GoogleApplicationCredentials string

	MaxFileSizeMB int64 = 15
)

func InitConfig() error {

	// load .env if exists
	_ = godotenv.Load()

	// Production
	Production = os.Getenv("PRODUCTION") == "true"

	// cookie settings
	Secure = os.Getenv("COOKIE_SECURE") == "true"

	// frontend
	FrontendServer = os.Getenv("FRONTEND_SERVER")
	FrontendPort = os.Getenv("FRONTEND_PORT")

	// backend
	BackendServer = os.Getenv("BACKEND_SERVER")
	BackendPort = os.Getenv("BACKEND_PORT")

	// urls
	if Production {
		FrontendBaseURL = FrontendServer
		BackendBaseURL = BackendServer
	} else {
		FrontendBaseURL = FrontendServer + ":" + FrontendPort
		BackendBaseURL = BackendServer + ":" + BackendPort
	}

	// database
	DBserver = os.Getenv("DB_SERVER")
	DBport, _ = strconv.Atoi(os.Getenv("DB_PORT"))
	DBdatabase = os.Getenv("DB_DATABASE")
	DBIdUser = os.Getenv("DB_USER")
	DBpassword = os.Getenv("DB_PASSWORD")

	// internal API
	AkquiseToolAPIKey = os.Getenv("AKQUISE_TOOL_API_KEY")

	// email (Postmark)
	PostmarkServerToken = os.Getenv("POSTMARK_SERVER_TOKEN")
	PostmarkFromEmail = os.Getenv("POSTMARK_FROM_EMAIL")
	PostmarkMessageStream = os.Getenv("POSTMARK_MESSAGE_STREAM")

	// Google Drive
	GoogleApplicationCredentials = os.Getenv("GOOGLE_APPLICATION_CREDENTIALS")

	return nil
}
