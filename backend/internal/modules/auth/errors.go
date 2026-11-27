package auth

import "errors"

var (
	ErrPhoneTaken         = errors.New("phone_taken")
	ErrInvalidPhone       = errors.New("invalid_phone")
	ErrEmailTaken         = errors.New("email_taken")
	ErrInvalidCredentials = errors.New("invalid_credentials")
	ErrAccountDisabled    = errors.New("account_disabled")
	ErrIdentifierRequired = errors.New("identifier_required")
	ErrOTPRateLimited     = errors.New("otp_rate_limited")
	ErrOTPExpired         = errors.New("otp_expired")
	ErrOTPIncorrect       = errors.New("otp_incorrect")
	ErrOTPSendFailed      = errors.New("otp_send_failed")
)

// authFailure is the client-facing shape of a sign-in problem: HTTP status, machine code and a
// friendly bilingual message ("English"). Raw service/driver text is never sent to clients.
type authFailure struct {
	Status  int
	Code    string
	Message string
}

var authFailures = map[error]authFailure{
	ErrInvalidCredentials: {401, "invalid_credentials", "Incorrect phone/email or password. Please check and try again"},
	ErrAccountDisabled:    {403, "account_disabled", "Your account is currently disabled. Please contact support"},
	ErrIdentifierRequired: {400, "identifier_required", "Enter your phone number or email"},
	ErrOTPRateLimited:     {429, "otp_rate_limited", "Too many code requests. Please wait a few minutes and try again"},
	ErrOTPExpired:         {401, "otp_expired", "This code has expired. Please request a new one"},
	ErrOTPIncorrect:       {401, "otp_incorrect", "That code is not correct. Check the SMS and try again"},
	ErrOTPSendFailed:      {502, "otp_send_failed", "We could not send the SMS right now. Please try again shortly"},
}

// lookupAuthFailure finds the friendly response for a known sign-in error.
func lookupAuthFailure(err error) (authFailure, bool) {
	for sentinel, f := range authFailures {
		if errors.Is(err, sentinel) {
			return f, true
		}
	}
	return authFailure{}, false
}
