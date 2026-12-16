package models

import (
	"errors"
	"strings"
	"testing"
)

func TestUserRequestValidate(t *testing.T) {
	tests := map[string]struct {
		username  string
		wantValid bool
	}{
		"valid simple":           {username: "alice", wantValid: true},
		"valid with underscores": {username: "alice_smith", wantValid: true},
		"valid minimum length":   {username: "ab", wantValid: true},
		"valid maximum length":   {username: strings.Repeat("a", 100), wantValid: true},
		"empty":                  {username: ""},
		"too short":              {username: "a"},
		"too long":               {username: strings.Repeat("a", 101)},
		"uppercase":              {username: "Alice"},
		"starts with underscore": {username: "_alice"},
		"ends with underscore":   {username: "alice_"},
		"contains digits":        {username: "alice1"},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := UserRequest{Username: tt.username}.Validate()
			if tt.wantValid {
				if err != nil {
					t.Fatalf("Validate() = %v, want nil", err)
				}

				return
			}
			var fieldErrors FieldErrors
			if !errors.As(err, &fieldErrors) {
				t.Fatalf("Validate() = %v, want FieldErrors", err)
			}
			if len(fieldErrors) != 1 || fieldErrors[0].Pointer != "#/username" {
				t.Fatalf("field errors = %+v, want one error on #/username", fieldErrors)
			}
		})
	}
}

func TestFieldErrorsError(t *testing.T) {
	empty := FieldErrors{}
	if empty.Error() != "" {
		t.Fatalf("Error() = %q, want empty", empty.Error())
	}

	fieldErrors := FieldErrors{{Pointer: "#/username", Detail: "invalid username"}}
	if got, want := fieldErrors.Error(), "#/username: invalid username"; got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
}
