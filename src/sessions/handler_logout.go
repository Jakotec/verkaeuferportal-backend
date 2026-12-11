package sessions

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
	"verkaeuferportal-backend/src/database"
	"verkaeuferportal-backend/src/generic"
	"verkaeuferportal-backend/src/middleware"
)

func Logout(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			generic.Error(w, 405, 40500, "Invalid HTTP method used: "+r.Method)
			return
		}

		clearSessionCookie(w)

		userSession, ok := middleware.GetUserFromContext(r.Context())
		cookie, err := r.Cookie("session_token")
		if !ok || err != nil {
			slog.Info("logout without valid session")
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(200)
			json.NewEncoder(w).Encode(map[string]string{"message": "Success"})
			return
		}

		conditions := map[string]interface{}{
			generic.COL_USERS_ID:            userSession.IdUser,
			generic.COL_USERS_SESSION_TOKEN: cookie.Value,
		}
		columns := []string{generic.COL_USERS_SESSION_TOKEN, generic.COL_USERS_SESSION_TOKEN_EXPIRES_AT}
		values := []interface{}{nil, nil}
		_, err = database.UpdateCond(db, generic.TBL_USERS, columns, values, conditions)
		if err != nil {
			generic.Error(w, 500, 50000, "Failed to remove session token: "+err.Error())
			return
		}

		slog.Info("user logged out", "idUser", userSession.IdUser)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]string{"message": "Success"})
	}
}

func clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0).UTC(),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   generic.Secure,
		SameSite: generic.CookieSameSite,
	})
}
