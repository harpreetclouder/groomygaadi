// Package problem renders errors as RFC 9457 `application/problem+json` with the stable codes from the contract.
package problem

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/groomygaadi/api/internal/gen/api"
	"github.com/groomygaadi/api/internal/platform/reqid"
)

type Code string

const (
	CodeValidation            Code = "VALIDATION_FAILED"
	CodeUnauthenticated       Code = "UNAUTHENTICATED"
	CodeForbidden             Code = "FORBIDDEN"
	CodeNotFound              Code = "NOT_FOUND"
	CodeRateLimited           Code = "RATE_LIMITED"
	CodeOTPInvalid            Code = "OTP_INVALID"
	CodeOTPExpired            Code = "OTP_EXPIRED"
	CodeOTPLocked             Code = "OTP_LOCKED"
	CodeVersionConflict       Code = "VERSION_CONFLICT"
	CodeAlreadyExists         Code = "ALREADY_EXISTS"
	CodeProviderNotConfigured Code = "PROVIDER_NOT_CONFIGURED"
	CodeProviderUnavailable   Code = "PROVIDER_UNAVAILABLE"
	CodeInternal              Code = "INTERNAL"
)

// Error is a domain or transport error that maps to one problem+json response.
type Error struct {
	Status            int
	Code              Code
	Detail            string
	Fields            []api.FieldError
	RetryAfterSeconds int
}

func (e *Error) Error() string { return string(e.Code) + ": " + e.Detail }

var titles = map[Code]string{
	CodeValidation:            "Validation failed",
	CodeUnauthenticated:       "Sign in required",
	CodeForbidden:             "Not allowed",
	CodeNotFound:              "Not found",
	CodeRateLimited:           "Too many requests",
	CodeOTPInvalid:            "Code not accepted",
	CodeOTPExpired:            "Code expired",
	CodeOTPLocked:             "Too many wrong codes",
	CodeVersionConflict:       "Changed by someone else",
	CodeAlreadyExists:         "Already exists",
	CodeProviderNotConfigured: "Provider not configured",
	CodeProviderUnavailable:   "Provider unavailable",
	CodeInternal:              "Something went wrong",
}

func Validation(fields ...api.FieldError) *Error {
	return &Error{Status: http.StatusBadRequest, Code: CodeValidation, Detail: "One or more fields are invalid.", Fields: fields}
}

func Field(field, message string) api.FieldError {
	return api.FieldError{Field: field, Message: message}
}

func Unauthenticated() *Error {
	return &Error{Status: http.StatusUnauthorized, Code: CodeUnauthenticated, Detail: "Sign in to continue."}
}

func Forbidden(detail string) *Error {
	return &Error{Status: http.StatusForbidden, Code: CodeForbidden, Detail: detail}
}

func NotFound(detail string) *Error {
	return &Error{Status: http.StatusNotFound, Code: CodeNotFound, Detail: detail}
}

func Conflict(code Code, detail string) *Error {
	return &Error{Status: http.StatusConflict, Code: code, Detail: detail}
}

func Internal() *Error {
	return &Error{Status: http.StatusInternalServerError, Code: CodeInternal, Detail: "Something went wrong. Please try again."}
}

// Write renders err. Non-problem errors are logged server-side and returned as INTERNAL without details.
func Write(w http.ResponseWriter, r *http.Request, err error) {
	var pe *Error
	if !errors.As(err, &pe) {
		slog.ErrorContext(r.Context(), "unhandled error", "error", err, "request_id", reqid.From(r.Context()))
		pe = Internal()
	}

	detail := pe.Detail
	instance := r.URL.Path
	body := api.Problem{
		Code:     api.ProblemCode(pe.Code),
		Detail:   &detail,
		Instance: &instance,
		Status:   int32(pe.Status),
		Title:    titles[pe.Code],
		Type:     "urn:gg:problem:" + strings.ToLower(strings.ReplaceAll(string(pe.Code), "_", "-")),
	}
	if id := reqid.From(r.Context()); id != "" {
		body.RequestId = &id
	}
	if len(pe.Fields) > 0 {
		fields := pe.Fields
		body.Errors = &fields
	}
	if pe.RetryAfterSeconds > 0 {
		ra := int32(pe.RetryAfterSeconds)
		body.RetryAfterSeconds = &ra
		w.Header().Set("Retry-After", strconv.Itoa(pe.RetryAfterSeconds))
	}

	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(pe.Status)
	_ = json.NewEncoder(w).Encode(body)
}
