package response

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   interface{} `json:"error,omitempty"`
}

var rawDBLeakMarkers = []string{
	"sqlstate",
	"pq:",
	"error:",
	"violates ",
	"relation \"",
	"column \"",
	"current transaction is aborted",
	"invalid input syntax",
	"syntax error at or near",
	"deadlock detected",
	"gorm.io",
	"dial tcp",
	"connection refused",
	"unexpected eof",
	"duplicate key value",
	"null value in column",
}

func looksLikeRawInternalError(s string) bool {
	if s == "" {
		return false
	}
	lower := strings.ToLower(s)
	for _, m := range rawDBLeakMarkers {
		if strings.Contains(lower, m) {
			return true
		}
	}
	return false
}

func mapRawInternalError(raw string, fallback string) string {
	lower := strings.ToLower(raw)
	switch {
	case strings.Contains(lower, "23505") || strings.Contains(lower, "duplicate key"):
		return "A record with these details already exists."
	case strings.Contains(lower, "23503") || strings.Contains(lower, "foreign key constraint"):
		return "A referenced record was not found or is still in use."
	case strings.Contains(lower, "23502") || strings.Contains(lower, "not-null constraint") || strings.Contains(lower, "null value in column"):
		return "A required field is missing."
	case strings.Contains(lower, "22p02") || strings.Contains(lower, "invalid input syntax"):
		return "Invalid input format provided."
	case strings.Contains(lower, "25p02") || strings.Contains(lower, "current transaction is aborted"):
		return "Could not complete the operation. Please try again."
	case strings.Contains(lower, "40p01") || strings.Contains(lower, "deadlock detected"):
		return "The system was busy processing another request. Please try again."
	}
	if fallback != "" && !looksLikeRawInternalError(fallback) {
		return fallback
	}
	return "Something went wrong while processing your request. Please try again."
}

func JSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func Success(w http.ResponseWriter, status int, message string, data interface{}) {
	JSON(w, status, APIResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func Error(w http.ResponseWriter, status int, message string, errDetail ...interface{}) {
	safeMsg := message
	if looksLikeRawInternalError(safeMsg) {
		log.Printf("[API_ERROR] status=%d sanitized_message raw=%q", status, safeMsg)
		safeMsg = mapRawInternalError(safeMsg, "")
	}

	var detail interface{}
	if len(errDetail) > 0 && errDetail[0] != nil {
		switch v := errDetail[0].(type) {
		case string:
			if looksLikeRawInternalError(v) {
				log.Printf("[API_ERROR] status=%d msg=%q raw_detail=%q", status, safeMsg, v)
				detail = mapRawInternalError(v, safeMsg)
			} else {
				detail = v
			}
		case error:
			raw := v.Error()
			if looksLikeRawInternalError(raw) {
				log.Printf("[API_ERROR] status=%d msg=%q raw_err=%q", status, safeMsg, raw)
				detail = mapRawInternalError(raw, safeMsg)
			} else {
				detail = raw
			}
		default:
			// Preserve structured error objects (e.g. { code: "CONFIRM_REQUIRED", ... })
			detail = v
		}
	}

	JSON(w, status, APIResponse{
		Success: false,
		Message: safeMsg,
		Error:   detail,
	})
}
