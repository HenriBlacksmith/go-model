package models

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
)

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

// validateStruct applies the supported field rules from a model's validate tags.
func validateStruct(value any) error {
	model := reflect.ValueOf(value)
	if model.Kind() == reflect.Pointer {
		if model.IsNil() {
			return errors.New("cannot validate a nil model")
		}
		model = model.Elem()
	}
	if model.Kind() != reflect.Struct {
		return fmt.Errorf("cannot validate %s; expected a struct", model.Kind())
	}

	var fieldErrors FieldErrors
	modelType := model.Type()
	for i := 0; i < model.NumField(); i++ {
		fieldType := modelType.Field(i)
		if !fieldType.IsExported() {
			continue
		}
		rules := fieldType.Tag.Get("validate")
		if rules == "" {
			continue
		}

		jsonName, _, _ := strings.Cut(fieldType.Tag.Get("json"), ",")
		if jsonName == "-" {
			continue
		}
		if jsonName == "" {
			jsonName = fieldType.Name
		}

		detail, err := validateField(model.Field(i), rules)
		if err != nil {
			return fmt.Errorf("validate %s.%s: %w", modelType.Name(), fieldType.Name, err)
		}
		if detail != "" {
			if message := fieldType.Tag.Get("validate_error"); message != "" {
				detail = message
			}
			fieldErrors = append(fieldErrors, ValidationError{
				Pointer: "#/" + escapeJSONPointer(jsonName),
				Detail:  detail,
			})
		}
	}
	if len(fieldErrors) > 0 {
		return fieldErrors
	}

	return nil
}

func validateField(value reflect.Value, rules string) (string, error) {
	for rule := range strings.SplitSeq(rules, ",") {
		name, parameter, hasParameter := strings.Cut(strings.TrimSpace(rule), "=")
		switch name {
		case "required":
			if hasParameter {
				return "", errors.New("required does not accept a parameter")
			}
			if value.IsZero() {
				return "is required", nil
			}
		case "min", "max":
			if !hasParameter || value.Kind() != reflect.String {
				return "", fmt.Errorf("%s requires a string field and an integer parameter", name)
			}
			limit, err := strconv.Atoi(parameter)
			if err != nil || limit < 0 {
				return "", fmt.Errorf("%s has an invalid limit %q", name, parameter)
			}
			if name == "min" && value.Len() < limit {
				return fmt.Sprintf("must be at least %d characters", limit), nil
			}
			if name == "max" && value.Len() > limit {
				return fmt.Sprintf("must be at most %d characters", limit), nil
			}
		case "pattern":
			if !hasParameter || value.Kind() != reflect.String {
				return "", errors.New("pattern requires a string field and a regular expression")
			}
			pattern, err := regexp.Compile(parameter)
			if err != nil {
				return "", fmt.Errorf("pattern is invalid: %w", err)
			}
			if !pattern.MatchString(value.String()) {
				return "has an invalid format", nil
			}
		default:
			return "", fmt.Errorf("unknown validation rule %q", name)
		}
	}

	return "", nil
}

func escapeJSONPointer(value string) string {
	value = strings.ReplaceAll(value, "~", "~0")

	return strings.ReplaceAll(value, "/", "~1")
}
