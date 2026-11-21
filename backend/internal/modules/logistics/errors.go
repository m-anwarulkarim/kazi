package logistics

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type logisticsUserError struct {
	Msg    string
	Status int
	Code   string
	Data   map[string]interface{}
}

func (e *logisticsUserError) Error() string { return e.Msg }

func newLogisticsUserErr(status int, code, msg string) error {
	return &logisticsUserError{Msg: msg, Status: status, Code: code}
}

func newLogisticsUserErrData(status int, code, msg string, data map[string]interface{}) error {
	return &logisticsUserError{Msg: msg, Status: status, Code: code, Data: data}
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		return pg.Code == "23505"
	}
	// Fallback for errors that lost their typed form (wrapped or translated by the ORM).
	m := err.Error()
	return strings.Contains(m, "SQLSTATE 23505") || strings.Contains(m, "duplicate key value")
}

func logisticsFail(w http.ResponseWriter, op string, err error, userStatus int) {
	var ue *logisticsUserError
	if errors.As(err, &ue) {
		status := ue.Status
		if status == 0 {
			status = userStatus
		}
		payload := map[string]interface{}{}
		if ue.Code != "" {
			payload["code"] = ue.Code
		}
		for k, v := range ue.Data {
			payload[k] = v
		}
		if len(payload) > 0 {
			response.Error(w, status, ue.Msg, payload)
		} else {
			response.Error(w, status, ue.Msg)
		}
		return
	}

	log.Printf("[logistics] %s: %v", op, err)
	if isUniqueViolation(err) {
		response.Error(w, http.StatusConflict, "This record already exists | এই তথ্য আগে থেকেই আছে", map[string]interface{}{"code": "duplicate"})
		return
	}

	response.Error(w, userStatus, "Something went wrong. Please try again. | কিছু ভুল হয়েছে। অনুগ্রহ করে আবার চেষ্টা করুন।", map[string]interface{}{"code": "internal_error"})
}
