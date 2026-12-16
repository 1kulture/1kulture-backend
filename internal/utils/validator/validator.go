package validator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

var (
	Validate   *validator.Validate
	initMu     sync.Mutex
	emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	phoneRegex = regexp.MustCompile(`^\+?[0-9\s\-\(\)]{10,20}$`)
)

type ValidationError struct {
	Field   string      `json:"field"`
	Message string      `json:"message"`
	Tag     string      `json:"tag"`
	Value   interface{} `json:"value,omitempty"`
	Param   string      `json:"param,omitempty"`
}

type ValidationErrors []ValidationError

func (ve ValidationErrors) Error() string {
	if len(ve) == 0 {
		return ""
	}
	var messages []string
	for _, e := range ve {
		messages = append(messages, e.Message)
	}
	return strings.Join(messages, "; ")
}

func Init() {
	initMu.Lock()
	defer initMu.Unlock()

	v := validator.New()
	Validate = v

	// Register custom validators
	registerCustomValidators()

	// Register custom tag name function to use JSON tags
	Validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})
}

func ensureInit() {
	if Validate == nil {
		Init()
	}
}

func registerCustomValidators() {
	_ = Validate.RegisterValidation("uuid", validateUUID)
	_ = Validate.RegisterValidation("phone", validatePhone)
	_ = Validate.RegisterValidation("password_strength", validatePasswordStrength)
	_ = Validate.RegisterValidation("no_spaces", validateNoSpaces)
	_ = Validate.RegisterValidation("not_empty", validateNotEmpty)
	_ = Validate.RegisterValidation("valid_name", validateName)
	_ = Validate.RegisterValidation("future_date", validateFutureDate)
	_ = Validate.RegisterValidation("past_date", validatePastDate)
	_ = Validate.RegisterValidation("valid_url", validateURL)
	_ = Validate.RegisterValidation("alphanumeric", validateAlphanumeric)
}

func validateUUID(fl validator.FieldLevel) bool {
	value := fl.Field().String()
	if value == "" {
		return true // Let required validator handle empty
	}
	_, err := uuid.Parse(value)
	return err == nil
}

func validatePhone(fl validator.FieldLevel) bool {
	value := fl.Field().String()
	if value == "" {
		return true
	}
	return phoneRegex.MatchString(value)
}

func validatePasswordStrength(fl validator.FieldLevel) bool {
	password := fl.Field().String()
	if password == "" {
		return true
	}

	if len(password) < 8 {
		return false
	}

	var (
		hasUpper   bool
		hasLower   bool
		hasNumber  bool
		hasSpecial bool
	)

	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsNumber(char):
			hasNumber = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}

	return hasUpper && hasLower && hasNumber && hasSpecial
}

func validateNoSpaces(fl validator.FieldLevel) bool {
	value := fl.Field().String()
	return !strings.ContainsAny(value, " \t\r\n")
}

func validateNotEmpty(fl validator.FieldLevel) bool {
	value := fl.Field().String()
	return strings.TrimSpace(value) != ""
}

func validateName(fl validator.FieldLevel) bool {
	name := fl.Field().String()
	if name == "" {
		return true
	}

	// Name should only contain letters, spaces, hyphens, and apostrophes
	for _, char := range name {
		if !unicode.IsLetter(char) && char != ' ' && char != '-' && char != '\'' {
			return false
		}
	}
	return true
}

func validateFutureDate(fl validator.FieldLevel) bool {
	date, ok := fl.Field().Interface().(time.Time)
	if !ok {
		return false
	}
	return date.After(time.Now())
}

func validatePastDate(fl validator.FieldLevel) bool {
	date, ok := fl.Field().Interface().(time.Time)
	if !ok {
		return false
	}
	return date.Before(time.Now())
}

func validateURL(fl validator.FieldLevel) bool {
	urlStr := fl.Field().String()
	if urlStr == "" {
		return true
	}
	_, err := url.ParseRequestURI(urlStr)
	return err == nil
}

func validateAlphanumeric(fl validator.FieldLevel) bool {
	value := fl.Field().String()
	if value == "" {
		return true
	}
	for _, char := range value {
		if !unicode.IsLetter(char) && !unicode.IsNumber(char) {
			return false
		}
	}
	return true
}

// Struct validates a struct and returns validation errors
func Struct(s interface{}) ValidationErrors {
	ensureInit()
	err := Validate.Struct(s)
	return toValidationErrors(err)
}

// StructCtx validates a struct with context
func StructCtx(ctx context.Context, s interface{}) ValidationErrors {
	ensureInit()
	err := Validate.StructCtx(ctx, s)
	return toValidationErrors(err)
}

func toValidationErrors(err error) ValidationErrors {
	if err == nil {
		return nil
	}

	var errs ValidationErrors
	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, e := range validationErrors {
			fieldPath := formatFieldPath(e)
			errs = append(errs, ValidationError{
				Field:   fieldPath,
				Message: getValidationMessage(e, fieldPath),
				Tag:     e.Tag(),
				Value:   e.Value(),
				Param:   e.Param(),
			})
		}
	}
	return errs
}

func formatFieldPath(e validator.FieldError) string {
	ns := e.Namespace()
	if idx := strings.Index(ns, "."); idx >= 0 && idx+1 < len(ns) {
		return ns[idx+1:]
	}
	return e.Field()
}

// TranslateBindError turns Gin/JSON binding failures into frontend-friendly ValidationErrors.
func TranslateBindError(err error) ValidationErrors {
	if err == nil {
		return nil
	}
	if errors.Is(err, io.EOF) {
		return ValidationErrors{{
			Field:   "body",
			Message: "Request body is required and must be valid JSON",
			Tag:     "required",
		}}
	}

	var syntaxErr *json.SyntaxError
	if errors.As(err, &syntaxErr) {
		return ValidationErrors{{
			Field:   "body",
			Message: fmt.Sprintf("Malformed JSON syntax near byte %d; check quotes, commas, and braces", syntaxErr.Offset),
			Tag:     "json",
		}}
	}

	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		field := strings.TrimSpace(typeErr.Field)
		if field == "" {
			field = "body"
		}
		return ValidationErrors{{
			Field:   field,
			Message: fmt.Sprintf("%s must be %s (received %s)", field, describeExpectedJSONType(typeErr.Type), typeErr.Value),
			Tag:     "type",
		}}
	}

	var timeErr *time.ParseError
	if errors.As(err, &timeErr) {
		return ValidationErrors{{
			Field:   "datetime",
			Message: fmt.Sprintf("Invalid date/time %q; expected ISO-8601 / RFC3339 format such as 2026-12-20T18:00:00Z", timeErr.Value),
			Tag:     "datetime",
		}}
	}

	return ValidationErrors{{
		Field:   "body",
		Message: "Invalid request payload; verify JSON formatting, field names, and value types",
		Tag:     "invalid_json",
	}}
}

func describeExpectedJSONType(t reflect.Type) string {
	if t == nil {
		return "a valid JSON value"
	}
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t == reflect.TypeOf(time.Time{}) {
		return "an ISO-8601 / RFC3339 timestamp string (e.g. 2026-12-20T18:00:00Z)"
	}
	if t == reflect.TypeOf(uuid.UUID{}) {
		return "a valid UUID string (e.g. 550e8400-e29b-41d4-a716-446655440000)"
	}
	switch t.Kind() {
	case reflect.String:
		return "a string"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return "a whole number (integer)"
	case reflect.Float32, reflect.Float64:
		return "a number"
	case reflect.Bool:
		return "a boolean (true or false)"
	case reflect.Slice, reflect.Array:
		return "a JSON array"
	case reflect.Struct, reflect.Map:
		return "a JSON object"
	default:
		return "a valid value"
	}
}

func isNumericKind(k reflect.Kind) bool {
	switch k {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	default:
		return false
	}
}

func getValidationMessage(e validator.FieldError, field string) string {
	param := e.Param()
	kind := e.Kind()

	switch e.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", field)
	case "required_if":
		return fmt.Sprintf("%s is required when %s", field, param)
	case "required_unless":
		return fmt.Sprintf("%s is required unless %s", field, param)
	case "required_with":
		return fmt.Sprintf("%s is required when %s is present", field, param)
	case "required_without":
		return fmt.Sprintf("%s is required when %s is not present", field, param)
	case "email":
		return fmt.Sprintf("%s must be a valid email address (e.g. name@example.com)", field)
	case "min":
		if kind == reflect.Slice || kind == reflect.Array || kind == reflect.Map {
			return fmt.Sprintf("%s must contain at least %s item(s)", field, param)
		}
		if isNumericKind(kind) {
			return fmt.Sprintf("%s must be at least %s", field, param)
		}
		return fmt.Sprintf("%s must be at least %s characters long", field, param)
	case "max":
		if kind == reflect.Slice || kind == reflect.Array || kind == reflect.Map {
			return fmt.Sprintf("%s must contain at most %s item(s)", field, param)
		}
		if isNumericKind(kind) {
			return fmt.Sprintf("%s must be at most %s", field, param)
		}
		return fmt.Sprintf("%s must be at most %s characters long", field, param)
	case "len":
		if kind == reflect.Slice || kind == reflect.Array || kind == reflect.Map {
			return fmt.Sprintf("%s must contain exactly %s item(s)", field, param)
		}
		if isNumericKind(kind) {
			return fmt.Sprintf("%s must equal %s", field, param)
		}
		return fmt.Sprintf("%s must be exactly %s characters long", field, param)
	case "oneof":
		choices := strings.Join(strings.Fields(param), ", ")
		return fmt.Sprintf("%s must be one of: %s", field, choices)
	case "uuid":
		return fmt.Sprintf("%s must be a valid UUID (e.g. 550e8400-e29b-41d4-a716-446655440000)", field)
	case "uuid4":
		return fmt.Sprintf("%s must be a valid UUID v4", field)
	case "url", "valid_url":
		return fmt.Sprintf("%s must be a valid URL starting with http:// or https://", field)
	case "numeric":
		return fmt.Sprintf("%s must contain only digits (0-9)", field)
	case "alphanumeric":
		return fmt.Sprintf("%s must contain only letters and numbers (no spaces or symbols)", field)
	case "uppercase":
		return fmt.Sprintf("%s must be uppercase letters (e.g. NGN, USD)", field)
	case "lowercase":
		return fmt.Sprintf("%s must be lowercase letters", field)
	case "eq":
		if field == "accept_terms" && param == "true" {
			return "accept_terms must be set to true to accept the terms and conditions"
		}
		return fmt.Sprintf("%s must be equal to %s", field, param)
	case "ne":
		return fmt.Sprintf("%s must not be equal to %s", field, param)
	case "gt":
		return fmt.Sprintf("%s must be greater than %s", field, param)
	case "gte":
		return fmt.Sprintf("%s must be greater than or equal to %s", field, param)
	case "lt":
		return fmt.Sprintf("%s must be less than %s", field, param)
	case "lte":
		return fmt.Sprintf("%s must be less than or equal to %s", field, param)
	case "nefield":
		return fmt.Sprintf("%s must be different from %s", field, camelToSnake(param))
	case "eqfield":
		return fmt.Sprintf("%s must match %s", field, camelToSnake(param))
	case "jwt":
		return fmt.Sprintf("%s must be a valid JWT token", field)
	case "password_strength":
		return fmt.Sprintf("%s must be at least 8 characters and include uppercase, lowercase, number, and special character", field)
	case "no_spaces":
		return fmt.Sprintf("%s must not contain spaces", field)
	case "not_empty":
		return fmt.Sprintf("%s cannot be blank", field)
	case "valid_name":
		return fmt.Sprintf("%s can only contain letters, spaces, hyphens, and apostrophes", field)
	case "phone":
		return fmt.Sprintf("%s must be a valid phone number (e.g. +2348012345678)", field)
	case "future_date":
		return fmt.Sprintf("%s must be a future date/time", field)
	case "past_date":
		return fmt.Sprintf("%s must be a past date/time", field)
	default:
		return fmt.Sprintf("%s failed %s validation", field, e.Tag())
	}
}

func camelToSnake(s string) string {
	var out strings.Builder
	for i, r := range s {
		if i > 0 && unicode.IsUpper(r) {
			out.WriteByte('_')
		}
		out.WriteRune(unicode.ToLower(r))
	}
	return out.String()
}

// ValidateEmail checks if email is valid
func ValidateEmail(email string) bool {
	return emailRegex.MatchString(email)
}

// ValidatePhone checks if phone number is valid
func ValidatePhone(phone string) bool {
	return phoneRegex.MatchString(phone)
}
