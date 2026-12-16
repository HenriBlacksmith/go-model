package models

import "strings"

// Validator is implemented by API request models that can check their own consistency.
type Validator interface {
	Validate() error
}

// FieldErrors is the error type returned by a Validate method. Each entry maps to
// one JSON pointer inside the request body, ready to be rendered as a problem response.
type FieldErrors []ValidationError

func (e FieldErrors) Error() string {
	if len(e) == 0 {
		return ""
	}
	details := make([]string, len(e))
	for i, field := range e {
		details[i] = field.Pointer + ": " + field.Detail
	}

	return strings.Join(details, "; ")
}
