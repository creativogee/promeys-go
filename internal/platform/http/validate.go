package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"github.com/go-playground/validator/v10"

	"github.com/promeys/promeys-go/internal/platform/crypto"
)

var validate *validator.Validate

func init() {
	validate = validator.New()

	// Use JSON tag names in error messages
	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	// Register custom password validation
	_ = validate.RegisterValidation("password", validatePassword)
}

// validatePassword is a custom validator for password complexity.
func validatePassword(fl validator.FieldLevel) bool {
	password := fl.Field().String()
	req := crypto.DefaultPasswordRequirements()
	return crypto.ValidatePassword(password, req) == nil
}

// Validator returns the shared validator instance.
func Validator() *validator.Validate {
	return validate
}

// DecodeJSON decodes JSON from request body into the given destination.
func DecodeJSON(r *http.Request, dest interface{}) error {
	if r.Body == nil {
		return errors.New("request body is empty")
	}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dest); err != nil {
		if err == io.EOF {
			return errors.New("request body is empty")
		}
		return fmt.Errorf("invalid JSON: %w", err)
	}

	return nil
}

// DecodeAndValidate decodes JSON and validates the struct.
func DecodeAndValidate(r *http.Request, dest interface{}) error {
	if err := DecodeJSON(r, dest); err != nil {
		return err
	}

	return Validate(dest)
}

// Validate validates a struct.
func Validate(s interface{}) error {
	return validate.Struct(s)
}

// ValidationErrors returns a map of field validation errors.
func ValidationErrors(err error) map[string]string {
	var validationErrs validator.ValidationErrors
	if !errors.As(err, &validationErrs) {
		return nil
	}

	errs := make(map[string]string)
	for _, e := range validationErrs {
		field := e.Field()
		errs[field] = validationMessage(e)
	}

	return errs
}

// validationMessage returns a human-readable validation error message.
func validationMessage(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return "This field is required"
	case "email":
		return "Invalid email address"
	case "min":
		if e.Type().Kind() == reflect.String {
			return fmt.Sprintf("Must be at least %s characters", e.Param())
		}
		return fmt.Sprintf("Must be at least %s", e.Param())
	case "max":
		if e.Type().Kind() == reflect.String {
			return fmt.Sprintf("Must be at most %s characters", e.Param())
		}
		return fmt.Sprintf("Must be at most %s", e.Param())
	case "len":
		return fmt.Sprintf("Must be exactly %s characters", e.Param())
	case "uuid":
		return "Must be a valid UUID"
	case "oneof":
		return fmt.Sprintf("Must be one of: %s", e.Param())
	case "numeric":
		return "Must be a number"
	case "alphanum":
		return "Must contain only letters and numbers"
	case "gt":
		return fmt.Sprintf("Must be greater than %s", e.Param())
	case "gte":
		return fmt.Sprintf("Must be greater than or equal to %s", e.Param())
	case "lt":
		return fmt.Sprintf("Must be less than %s", e.Param())
	case "lte":
		return fmt.Sprintf("Must be less than or equal to %s", e.Param())
	case "url":
		return "Must be a valid URL"
	case "e164":
		return "Must be a valid phone number (E.164 format)"
	case "password":
		return "Password must contain at least 8 characters, one uppercase letter, one lowercase letter, one digit, and one special character"
	default:
		return fmt.Sprintf("Failed validation: %s", e.Tag())
	}
}

// HandleValidationError sends a validation error response.
func HandleValidationError(w http.ResponseWriter, err error) {
	details := ValidationErrors(err)
	if details == nil {
		BadRequest(w, err.Error())
		return
	}

	ErrorWithDetails(w, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "Validation failed", details)
}

// BindRequest decodes and validates the request, returning appropriate error response on failure.
func BindRequest(w http.ResponseWriter, r *http.Request, dest interface{}) bool {
	if err := DecodeAndValidate(r, dest); err != nil {
		var validationErrs validator.ValidationErrors
		if errors.As(err, &validationErrs) {
			HandleValidationError(w, err)
		} else {
			BadRequest(w, err.Error())
		}
		return false
	}
	return true
}

// QueryParam gets a query parameter with a default value.
func QueryParam(r *http.Request, key, defaultValue string) string {
	value := r.URL.Query().Get(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// QueryParamInt gets a query parameter as an integer with a default value.
func QueryParamInt(r *http.Request, key string, defaultValue int) int {
	value := r.URL.Query().Get(key)
	if value == "" {
		return defaultValue
	}
	intVal, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}
	return intVal
}

// QueryParamBool gets a query parameter as a boolean with a default value.
func QueryParamBool(r *http.Request, key string, defaultValue bool) bool {
	value := r.URL.Query().Get(key)
	if value == "" {
		return defaultValue
	}
	boolVal, err := strconv.ParseBool(value)
	if err != nil {
		return defaultValue
	}
	return boolVal
}

// PathParam gets a path parameter from the request.
// Note: This requires Go 1.22+ for native routing or use with a router that sets path values.
func PathParam(r *http.Request, key string) string {
	return r.PathValue(key)
}
