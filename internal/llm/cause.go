package llm

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// Why a model failed, as far as the user can do something about it
// (docs/spec/models.md, When a model fails).
const (
	// CauseKey: the server refuses the key, or it is missing.
	CauseKey = "key"
	// CauseUnreachable: no answer from the server at all.
	CauseUnreachable = "unreachable"
	// CauseUnreadable: an answer Mira cannot read (decision 15).
	CauseUnreadable = "unreadable"
	// CauseSignIn: the model's subscription is not signed in, or its
	// sign-in was refused (docs/spec/subscription-sign-in.md).
	CauseSignIn = "signin"
)

// SignInError is a call that could not go out for its subscription's
// sign-in: none, or refused at the renewal. It is not tried again.
type SignInError struct {
	Model string
	// Expired: the sign-in was there and its renewal was refused.
	Expired bool
	Err     error
}

func (e *SignInError) Error() string {
	if e.Expired {
		return fmt.Sprintf("model %s: the subscription's sign-in expired, sign in again: %v", e.Model, e.Err)
	}
	return fmt.Sprintf("model %s: the subscription is not signed in", e.Model)
}

func (e *SignInError) Unwrap() error { return e.Err }

// Cause names why a model call failed: CauseKey, CauseUnreachable,
// CauseUnreadable, or "" for anything else. The caller makes sure the turn
// itself was not ended.
func Cause(err error) string {
	if err == nil {
		return ""
	}
	var unreadable *UnreadableError
	if errors.As(err, &unreadable) {
		return CauseUnreadable
	}
	var signIn *SignInError
	if errors.As(err, &signIn) {
		return CauseSignIn
	}
	var apiErr *Error
	if errors.As(err, &apiErr) {
		switch {
		case apiErr.StatusCode == http.StatusUnauthorized, apiErr.StatusCode == http.StatusForbidden:
			return CauseKey
		case apiErr.StatusCode == http.StatusBadRequest && namesTheKey(apiErr.Body):
			// Gemini answers a missing key with 400 "Missing or invalid
			// Authorization header" (seen 2026-11-05).
			return CauseKey
		}
		return ""
	}
	// No HTTP answer: refused, unresolved, broken off or out of time.
	return CauseUnreachable
}

func namesTheKey(body string) bool {
	b := strings.ToLower(body)
	return strings.Contains(b, "authorization") || strings.Contains(b, "api key") || strings.Contains(b, "api_key")
}
