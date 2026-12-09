package sessions

import (
	"crypto/subtle"
	"fmt"
	"net/http"
	"verkaeuferportal-backend/src/generic"
)

func AuthenticateAPISession(r *http.Request) (error, int, int) {

	// Get API key
	apiKey := r.Header.Get("X-API-Key")
	if apiKey == "" {
		return fmt.Errorf("API key missing"), 401, 40100
	}
	if generic.AkquiseToolAPIKey == "" || subtle.ConstantTimeCompare([]byte(apiKey), []byte(generic.AkquiseToolAPIKey)) != 1 {
		return fmt.Errorf("Invalid API key"), 401, 40100
	}

	return nil, 0, 0
}
