package generic

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// Error logging

var publicMessages = map[int]string{
	400: "Bad request",
	401: "Unauthorized",
	403: "Forbidden",
	404: "Not found",
	405: "Method not allowed",
	410: "Gone",
	413: "Payload too large",
	409: "Conflict",
	422: "Validation failed",
	429: "Too many requests",
	500: "Internal server error",
}

func Error(w http.ResponseWriter, statusCode int, errorCode int, privateMessage string) {
	slog.Error(privateMessage, "statusCode", statusCode, "errorCode", errorCode)

	publicMessage, exists := publicMessages[statusCode]
	if !exists {
		publicMessage = "An error occurred"
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"error":      publicMessage,
		"error_code": errorCode,
	})
}
