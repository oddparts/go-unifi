package unifi

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
)

// Match these with errors.Is. The typed errors below carry more, and each one
// that came from an HTTP answer also yields its *APIError to errors.As.
var (
	ErrNotFound      = errors.New("not found")
	ErrLoginRequired = errors.New("login required")
	// ErrOutcomeUnknown marks a write that failed in a way that leaves open
	// whether the controller carried it out, or one it accepted whose result could
	// not be read. Read the object before repeating it.
	ErrOutcomeUnknown = errors.New("the controller may or may not have made this change")
)

var errEmptyID = errors.New("the site and the id must not be empty")

// The codes the client decides by.
const (
	codeLoginRequired = "api.err.LoginRequired"
	// codeNoHotspotZone answers the create of a firewall zone that Network 10 stores
	// all the same, on a site without the predefined zones.
	codeNoHotspotZone      = "api.err.CouldNotFindHotspotFirewallZone"
	codeNoServer           = "api.err.CannotFindNetworkBySiteAndId"
	codeCannotAdopt        = "api.err.CannotAdopt"
	codeCannotAdoptUnknown = "api.err.CanNotAdoptUnknownDevice"
	codeUnknownDevice      = "api.err.UnknownDevice"
)

// RateLimitError indicates the controller rejected a request with HTTP 429
// (Too Many Requests). UniFi rate-limits POST /api/auth/login in particular, so
// a workflow that re-authenticates on every operation (username/password) can
// exhaust the limit. RetryAfter carries the controller's Retry-After hint when
// provided. Using API-key auth (UNIFI_API_KEY) avoids the per-request login
// entirely.
type RateLimitError struct {
	RetryAfter time.Duration

	api *APIError
}

func (err *RateLimitError) Unwrap() error { return err.api.orNil() }

func (err *RateLimitError) Error() string {
	if err.RetryAfter > 0 {
		return fmt.Sprintf(
			"rate limited by controller (retry after %s); consider API-key auth to avoid per-run login",
			err.RetryAfter,
		)
	}
	return "rate limited by controller; consider API-key auth to avoid per-run login"
}

type LoginRequiredError struct {
	APIKey bool // true when the rejection is for an API-key request

	api *APIError
}

func (err *LoginRequiredError) Is(target error) bool { return target == ErrLoginRequired }

func (err *LoginRequiredError) Unwrap() error { return err.api.orNil() }

func (err *LoginRequiredError) Error() string {
	if err.APIKey {
		return "API key rejected (HTTP 401): check that the key is valid and has not been revoked"
	}
	return "login required"
}

// NotFoundError says that an object does not exist: a list it should be in was
// read and lacks it. Any other 404 is only an *APIError, except from Do.
type NotFoundError struct {
	Type  string
	Attr  string
	Value string

	api *APIError
}

func (err *NotFoundError) Is(target error) bool { return target == ErrNotFound }

func (err *NotFoundError) Unwrap() error { return err.api.orNil() }

func (err *NotFoundError) Error() string {
	if err.Attr != "" && err.Value != "" {
		return fmt.Sprintf("not found: type=%s, attr=%s, value=%s", err.Type, err.Attr, err.Value)
	} else {
		return fmt.Sprintf("not found: type=%s", err.Type)
	}
}

// ValidationError is the controller's own account of why it rejected a
// field: which field, and the pattern the value had to match. The controller
// sends this alongside the error code, and the SDK used to drop it, leaving
// callers with a bare api.err.InvalidPayload and no way to tell which of
// eighty fields was at fault.
type ValidationError struct {
	Field   string `json:"field"`
	Pattern string `json:"pattern"`
}

// APIError is any answer in which the controller refused a request. RC, Message
// and Code are for people to read: a secret from the request is hidden in them,
// even one that is a part of a code. Decide with HasCode.
type APIError struct {
	RC      string
	Message string
	// Validation is the controller's field-level detail, when it named a field.
	// Reach it with errors.As on *APIError to map the failure back onto the
	// field that caused it.
	Validation *ValidationError

	// Code is the controller's error code, such as api.err.InvalidPayload,
	// whichever API answered, with secrets hidden. See HasCode.
	Code string
	// Status is the HTTP status. The v1 API can refuse with a 200.
	Status int
	Method string
	Path   string // as sent, without host or query
	// Body is the start of an answer that held no code or message. Credentials
	// in it are redacted.
	Body string

	notObject     bool // not from Do, or after a redirect
	loginRequired bool // the answer as a whole said so, not one item in it
	refused       bool // the answer is an envelope with rc "error"

	// rawCode is the code as it came. It is a pointer because fmt prints unexported
	// strings, and of a pointer in a struct only the address.
	rawCode *string
}

func (err *APIError) Is(target error) bool {
	switch target {
	case ErrNotFound:
		return err.Status == http.StatusNotFound && !err.notObject
	case ErrLoginRequired:
		return err.Status == http.StatusUnauthorized || err.HasCode(codeLoginRequired)
	}
	return false
}

// HasCode reports whether the controller answered with one of codes. It compares the
// code as it came, or Code in an APIError that is not from this client.
func (err *APIError) HasCode(codes ...string) bool {
	code := err.Code
	if err.rawCode != nil {
		code = *err.rawCode
	}
	return code != "" && slices.Contains(codes, code)
}

func (err *APIError) orNil() error {
	if err == nil {
		return nil
	}
	return err
}

func (err *APIError) Error() string {
	if err.Validation == nil || err.Validation.Field == "" {
		if err.Message == "" {
			return "the controller gave no reason"
		}
		return err.Message
	}

	detail := err.Validation.Field
	if err.Validation.Pattern != "" {
		detail = fmt.Sprintf("%s must match %s", detail, err.Validation.Pattern)
	} else {
		detail = fmt.Sprintf("%s is invalid", detail)
	}
	if err.Message == "" {
		return detail
	}
	return fmt.Sprintf("%s: %s", err.Message, detail)
}

// envelopeRefuses reports whether body is a v1 envelope with meta.rc "error".
func envelopeRefuses(body []byte) bool {
	var envelope struct {
		Meta struct {
			RC string `json:"rc"`
		} `json:"meta"`
	}
	// A v2 body of another shape fails to decode, and is no refusal.
	_ = json.Unmarshal(body, &envelope)
	return envelope.Meta.RC == "error"
}

// decodeAPIError reads the refusal in body, whichever API sent it, and blots
// secrets out of what it keeps.
func decodeAPIError(body []byte, secrets []string) *APIError {
	var answer struct {
		Meta meta `json:"meta"`
		Data []struct {
			// Measured on 10.4.57: the per-failure detail sits
			// directly on the data element, not under data[].meta.
			// Both are decoded because only the former is confirmed.
			RC         string           `json:"rc"`
			Message    string           `json:"msg"`
			Validation *ValidationError `json:"validationError"`
			Meta       meta             `json:"meta"`
		} `json:"data"`
		// Some responses carry the validation detail beside the
		// envelope rather than inside meta; take it from either.
		Validation *ValidationError `json:"validationError"`
		// The v2 API and UniFi OS answer without an envelope.
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	// Members of an unexpected type are skipped, and the rest still decoded.
	_ = json.Unmarshal(body, &answer)

	// data[] carries the specific failure -- which field, and what it
	// had to match -- while meta carries only a generic code. On a bad
	// enum value meta says api.err.InvalidPayload and data says
	// api.err.InvalidValue plus the field name and pattern, so prefer
	// data whenever it reports anything.
	found := answer.Meta
	for _, d := range answer.Data {
		detail := meta{RC: d.RC, Message: d.Message, Validation: d.Validation}
		if detail.RC != "error" {
			detail = d.Meta
		}
		if detail.RC == "error" {
			found = detail
			break
		}
	}
	redact := func(s string) string { return redactText(s, secrets) }
	code := found.Message
	err := &APIError{RC: redact(found.RC), Message: redact(code), Code: redact(code), Validation: found.Validation}
	if code == "" && (answer.Code != "" || answer.Message != "") {
		code = answer.Code
		err.RC, err.Code, err.Message = redact(code), redact(code), redact(answer.Message)
		switch {
		case err.Message == "":
			err.Message = err.Code
		case err.Code != "":
			err.Message = err.Code + ": " + err.Message
		}
	}
	err.rawCode = &code
	err.refused = answer.Meta.RC == "error"
	// UniFi OS answers in plain text.
	err.loginRequired = answer.Meta.Message == codeLoginRequired || answer.Code == codeLoginRequired ||
		string(bytes.TrimSpace(body)) == "Unauthorized"
	if err.Validation == nil {
		err.Validation = answer.Validation
	}
	if err.Message == "" {
		text := redactBody(body, secrets)
		err.Body = strings.ToValidUTF8(text[:min(len(text), 1024)], "")
	}
	if v := err.Validation; v != nil {
		v.Field, v.Pattern = redactText(v.Field, secrets), redactText(v.Pattern, secrets)
	}
	return err
}
