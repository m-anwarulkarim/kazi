package admin

import (
	"errors"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type AdminUserError struct {
	Msg    string
	Status int
	Code   string
	Data   map[string]interface{}
}

func (e *AdminUserError) Error() string { return e.Msg }

func newAdminUserErr(status int, code, msg string) error {
	return &AdminUserError{Msg: msg, Status: status, Code: code}
}

func newAdminUserErrData(status int, code, msg string, data map[string]interface{}) error {
	return &AdminUserError{Msg: msg, Status: status, Code: code, Data: data}
}

func isUniqueViolation(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "23505"
}

func adminFail(w http.ResponseWriter, op string, err error, defaultStatus int) {
	var ue *AdminUserError
	if errors.As(err, &ue) {
		status := ue.Status
		if status == 0 {
			status = defaultStatus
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

	log.Printf("[admin] %s: %v", op, err)
	if isUniqueViolation(err) {
		response.Error(w, http.StatusConflict, "This record already exists | এই তথ্য আগে থেকেই আছে", map[string]interface{}{"code": "duplicate"})
		return
	}

	response.Error(w, defaultStatus, "Something went wrong. Please try again. | কিছু ভুল হয়েছে। অনুগ্রহ করে আবার চেষ্টা করুন।", map[string]interface{}{"code": "internal_error"})
}
