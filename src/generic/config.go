package generic

import (
	"net/http"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

var (
	Production bool

	CookieSameSite http.SameSite
	Secure         bool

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

	PostmarkSenderName  string
	PostmarkSenderEmail string
	PostmarkEndpoint    string
	PostmarkAPIKey      string

	TurnStileSecretKey string

	GoogleApplicationCredentials string

	SupportEmail string

	SessionDurationDefault int   = 7
	MaxFileSizeMB          int64 = 15

	PrimaryColor string = "#1f95eb"
)

func InitConfig() error {

	// load .env if exists
	_ = godotenv.Load()

	// Production
	Production = os.Getenv("PRODUCTION") == "true"

	// cookie settings
	Secure = os.Getenv("COOKIE_SECURE") == "true"

	if Secure {
		CookieSameSite = http.SameSiteNoneMode
	} else {
		CookieSameSite = http.SameSiteLaxMode
	}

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

	// email
	PostmarkSenderName = "Verkäuferportal"
	PostmarkSenderEmail = "info@jakotec.de"
	PostmarkEndpoint = "https://api.postmarkapp.com/email"
	PostmarkAPIKey = os.Getenv("POSTMARK_API_KEY")

	// turnstile
	TurnStileSecretKey = os.Getenv("TURNSTILE_SECRET_KEY")

	// Google Drive
	GoogleApplicationCredentials = os.Getenv("GOOGLE_APPLICATION_CREDENTIALS")

	// support email
	SupportEmail = "support@jakotec.de"

	return nil
}
