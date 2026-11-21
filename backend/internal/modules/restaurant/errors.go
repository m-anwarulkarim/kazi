package restaurant

import (
	"errors"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

// Bilingual ("English | বাংলা") generic messages shown to merchant UIs.
const (
	restoFixMsgMerchantNotFound = "Merchant not found | মার্চেন্ট পাওয়া যায়নি"
	restoFixMsgInvalidBody      = "Invalid request body | অনুরোধের তথ্য সঠিক নয়"
	restoFixMsgInvalidStoreID   = "Invalid restaurant ID | রেস্তোরাঁর আইডি সঠিক নয়"
	restoFixMsgInvalidProductID = "Invalid product ID | পণ্যের আইডি সঠিক নয়"
	restoFixMsgAccessDenied     = "Access denied: not authorized to manage this store | অনুমতি নেই: এই স্টোর পরিচালনা করা যাবে না"
	restoFixMsgUnauthorized     = "Unauthorized | অনুমোদন নেই"
	restoFixMsgInternal         = "Something went wrong. Please try again. | কিছু ভুল হয়েছে। অনুগ্রহ করে আবার চেষ্টা করুন।"
	restoFixMsgConflict         = "This record already exists | এই তথ্য আগে থেকেই আছে"
)

// restoFixUserError is a service error whose message is safe (and intended) to show to the
// caller. Anything that is NOT a restoFixUserError is treated as internal (DB/driver text)
// and is logged instead of being returned to the client.
type restoFixUserError struct {
	Msg    string
	Status int                    // 0 = let the handler pick its default
	Code   string                 // optional machine code
	Data   map[string]interface{} // optional extra fields (e.g. missing docs)
}

func (e *restoFixUserError) Error() string { return e.Msg }

// restoFixUserErr builds a client-safe error ("English | বাংলা").
func restoFixUserErr(msg string) error { return &restoFixUserError{Msg: msg} }

// restoFixUserErrCode is restoFixUserErr with an HTTP status and a machine code.
func restoFixUserErrCode(status int, code, msg string) error {
	return &restoFixUserError{Msg: msg, Status: status, Code: code}
}

// restoFixUserErrData is restoFixUserErr with status, machine code, and extra data.
func restoFixUserErrData(status int, code, msg string, data map[string]interface{}) error {
	return &restoFixUserError{Msg: msg, Status: status, Code: code, Data: data}
}

// restoFixIsUniqueViolation reports a Postgres unique_violation (23505).
func restoFixIsUniqueViolation(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "23505"
}

// restoFixFail writes the response for a service/repository error. Client-safe errors keep their
// message (status = their own status, else userStatus); everything else is logged and answered
// with a generic bilingual message — raw DB text never reaches the client.
func restoFixFail(w http.ResponseWriter, op string, err error, userStatus int) {
	var ue *restoFixUserError
	if errors.As(err, &ue) {
		status := ue.Status
		if status == 0 {
			status = userStatus
		}
		if ue.Code != "" || len(ue.Data) > 0 {
			payload := map[string]interface{}{}
			if ue.Code != "" {
				payload["code"] = ue.Code
			}
			for k, v := range ue.Data {
				payload[k] = v
			}
			response.Error(w, status, ue.Msg, payload)
			return
		}
		response.Error(w, status, ue.Msg)
		return
	}
	if errors.Is(err, ErrInvalidStockRequest) {
		restoFixCoded(w, http.StatusBadRequest, "invalid_stock",
			"Invalid stock update request | স্টক আপডেটের অনুরোধ সঠিক নয়", map[string]interface{}{"detail": err.Error()})
		return
	}
	log.Printf("[merchant] %s: %v", op, err)
	if restoFixIsUniqueViolation(err) {
		response.Error(w, http.StatusConflict, restoFixMsgConflict, map[string]interface{}{"code": "duplicate"})
		return
	}
	response.Error(w, http.StatusInternalServerError, restoFixMsgInternal)
}

// restoFixCoded writes a bilingual error with a machine code.
func restoFixCoded(w http.ResponseWriter, status int, code, msg string, extra map[string]interface{}) {
	detail := map[string]interface{}{"code": code}
	for k, v := range extra {
		detail[k] = v
	}
	response.Error(w, status, msg, detail)
}
