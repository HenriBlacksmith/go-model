package models

import (
	"errors"
	"testing"
)

func TestValidateStruct(t *testing.T) {
	type request struct {
		Name string `json:"name"  validate:"required,min=2,max=5"`
		Code string `json:"a/b~c" validate:"pattern=^[A-Z]+$"`
	}

	err := validateStruct(request{Name: "", Code: "lower"})
	var fieldErrors FieldErrors
	if !errors.As(err, &fieldErrors) {
		t.Fatalf("validateStruct() = %v, want FieldErrors", err)
	}
	if len(fieldErrors) != 2 {
		t.Fatalf("field errors = %+v, want errors for both fields", fieldErrors)
	}
	if got, want := fieldErrors[0], (ValidationError{
		Pointer: "#/name",
		Detail:  "is required",
	}); got != want {
		t.Fatalf("first field error = %+v, want %+v", got, want)
	}
	if got, want := fieldErrors[1], (ValidationError{
		Pointer: "#/a~1b~0c",
		Detail:  "has an invalid format",
	}); got != want {
		t.Fatalf("second field error = %+v, want %+v", got, want)
	}
}

func TestValidateStructUsesCustomErrorMessage(t *testing.T) {
	type request struct {
		Name string `json:"name" validate:"min=2" validate_error:"name is invalid"`
	}

	err := validateStruct(request{Name: "a"})
	var fieldErrors FieldErrors
	if !errors.As(err, &fieldErrors) {
		t.Fatalf("validateStruct() = %v, want FieldErrors", err)
	}
	if len(fieldErrors) != 1 || fieldErrors[0].Detail != "name is invalid" {
		t.Fatalf("field errors = %+v, want custom message", fieldErrors)
	}
}

func TestValidateStructRejectsUnknownRule(t *testing.T) {
	type request struct {
		Name string `json:"name" validate:"unknown"`
	}

	if err := validateStruct(request{}); err == nil {
		t.Fatal("validateStruct() = nil, want configuration error")
	}
}
