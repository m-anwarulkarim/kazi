package auth

import "errors"

var (
	ErrPhoneTaken         = errors.New("phone_taken")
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
// friendly bilingual message ("English | বাংলা"). Raw service/driver text is never sent to clients.
type authFailure struct {
	Status  int
	Code    string
	Message string
}

var authFailures = map[error]authFailure{
	ErrInvalidCredentials: {401, "invalid_credentials", "Incorrect phone/email or password. Please check and try again | ফোন/ইমেইল বা পাসওয়ার্ড সঠিক নয়। আবার দেখে চেষ্টা করুন"},
	ErrAccountDisabled:    {403, "account_disabled", "Your account is currently disabled. Please contact support | আপনার অ্যাকাউন্টটি এখন বন্ধ আছে। সহায়তার জন্য সাপোর্টে যোগাযোগ করুন"},
	ErrIdentifierRequired: {400, "identifier_required", "Enter your phone number or email | আপনার ফোন নম্বর বা ইমেইল দিন"},
	ErrOTPRateLimited:     {429, "otp_rate_limited", "Too many code requests. Please wait a few minutes and try again | অনেকবার কোড চাওয়া হয়েছে। কয়েক মিনিট পরে আবার চেষ্টা করুন"},
	ErrOTPExpired:         {401, "otp_expired", "This code has expired. Please request a new one | কোডটির মেয়াদ শেষ হয়ে গেছে। নতুন কোড চেয়ে নিন"},
	ErrOTPIncorrect:       {401, "otp_incorrect", "That code is not correct. Check the SMS and try again | কোডটি সঠিক নয়। এসএমএস দেখে আবার চেষ্টা করুন"},
	ErrOTPSendFailed:      {502, "otp_send_failed", "We could not send the SMS right now. Please try again shortly | এখন এসএমএস পাঠানো যায়নি। একটু পরে আবার চেষ্টা করুন"},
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
