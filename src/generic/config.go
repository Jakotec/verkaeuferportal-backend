package generic

import (
	"os"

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

	return nil
}
