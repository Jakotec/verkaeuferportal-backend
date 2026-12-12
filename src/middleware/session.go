package middleware

import (
	"context"
	"database/sql"
	"net/http"
	"time"
	"verkaeuferportal-backend/src/database"
	"verkaeuferportal-backend/src/generic"
)

// Session Middleware
type UserSession struct {
	IdUser             int
	IdOrganization     int
	OrganizationStatus string
	Status             string
	ExpiresAt          time.Time
}

type contextKey string

const userContextKey contextKey = "user"

func SessionMiddleware(db *sql.DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			// Check origin for state changing methods
			if isStateChangingMethod(r.Method) {
				origin := r.Header.Get("Origin")
				if origin != generic.FrontendBaseURL {
					generic.Error(w, 403, 40300, "Invalid request origin")
					return
				}
			}

			// Check session token
			cookie, err := r.Cookie("session_token")
			if err != nil {
				generic.Error(w, 401, 40100, "No session token found")
				return
			}

			sessionToken := cookie.Value
			conditions := map[string]interface{}{generic.COL_SESSIONS_SESSION_TOKEN: sessionToken}

			var userSession UserSession
			columns := []string{generic.COL_SESSIONS_ID, generic.COL_SESSIONS_ID_ORGANIZATION, generic.COL_SESSIONS_ORGANIZATION_STATUS, generic.COL_SESSIONS_USER_STATUS, generic.COL_SESSIONS_SESSION_TOKEN_EXPIRES_AT}
			values := []interface{}{&userSession.IdUser, &userSession.IdOrganization, &userSession.OrganizationStatus, &userSession.Status, &userSession.ExpiresAt}
			err = database.SelectCond(db, generic.QRY_SESSIONS, columns, values, conditions)
			if err != nil {
				generic.Error(w, 401, 40100, "Invalid session token")
				return
			}

			if time.Now().After(userSession.ExpiresAt) {
				generic.Error(w, 401, 40100, "Session expired")
				return
			}

			if userSession.Status != generic.USER_STATUS_ACTIVE {
				generic.Error(w, 401, 40100, "User is not active")
				return
			}

			// Check organization status
			if userSession.OrganizationStatus != generic.ORGANIZATION_STATUS_ACTIVE && userSession.OrganizationStatus != generic.ORGANIZATION_STATUS_READ_ONLY {
				generic.Error(w, 403, 40302, "Organization access is blocked")
				return
			}

			ctx := context.WithValue(r.Context(), userContextKey, userSession)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// Retrieve the user session from the request context
func GetUserFromContext(ctx context.Context) (UserSession, bool) {
	userSession, ok := ctx.Value(userContextKey).(UserSession)
	return userSession, ok
}

// Only block state changing methods because GET requests sometimes lack origin
func isStateChangingMethod(method string) bool {
	return method == http.MethodPost || method == http.MethodPut || method == http.MethodPatch || method == http.MethodDelete
}
