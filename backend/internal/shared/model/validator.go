package model

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

var (
	phoneRegex      = regexp.MustCompile(`^(\+62|62|0)[0-9]{8,14}$`)
	postalCodeRegex = regexp.MustCompile(`^\d{5}$`)
	plCodeRegex     = regexp.MustCompile(`^PL[0-9A-Z]{4,30}$`)
	skuCodeRegex    = regexp.MustCompile(`^[A-Za-z0-9._-]{2,40}$`)
	slugRegex       = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{1,59}$`)
)

type StrictValidator struct {
	validate *validator.Validate
}

func NewStrictValidator() StrictValidator {
	v := validator.New(validator.WithRequiredStructEnabled())
	_ = v.RegisterValidation("id_phone", func(fl validator.FieldLevel) bool {
		return phoneRegex.MatchString(strings.TrimSpace(fl.Field().String()))
	})
	_ = v.RegisterValidation("postal_5", func(fl validator.FieldLevel) bool {
		return postalCodeRegex.MatchString(strings.TrimSpace(fl.Field().String()))
	})
	_ = v.RegisterValidation("no_ctrl", func(fl validator.FieldLevel) bool {
		for _, r := range fl.Field().String() {
			if unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t' {
				return false
			}
		}
		return true
	})
	_ = v.RegisterValidation("uuidv7", func(fl validator.FieldLevel) bool {
		id, err := uuid.Parse(strings.TrimSpace(fl.Field().String()))
		return err == nil && id.Version() == 7
	})
	_ = v.RegisterValidation("pl_code", func(fl validator.FieldLevel) bool {
		return plCodeRegex.MatchString(strings.TrimSpace(fl.Field().String()))
	})
	_ = v.RegisterValidation("sku_code", func(fl validator.FieldLevel) bool {
		return skuCodeRegex.MatchString(strings.TrimSpace(fl.Field().String()))
	})
	_ = v.RegisterValidation("slug", func(fl validator.FieldLevel) bool {
		return slugRegex.MatchString(strings.TrimSpace(fl.Field().String()))
	})
	_ = v.RegisterValidation("safe_filename", func(fl validator.FieldLevel) bool {
		s := strings.TrimSpace(fl.Field().String())
		if s == "" || strings.ContainsAny(s, "/\\\x00") || strings.Contains(s, "..") {
			return false
		}
		for _, r := range s {
			if unicode.IsControl(r) {
				return false
			}
		}
		return true
	})
	_ = v.RegisterValidation("safe_mockup_url", func(fl validator.FieldLevel) bool {
		s := strings.TrimSpace(fl.Field().String())
		if s == "" {
			return false
		}
		for _, r := range s {
			if unicode.IsControl(r) {
				return false
			}
		}
		lower := strings.ToLower(s)
		if strings.HasPrefix(lower, "javascript:") || strings.HasPrefix(lower, "vbscript:") || strings.HasPrefix(lower, "file:") || strings.HasPrefix(lower, "data:text/html") {
			return false
		}
		return strings.HasPrefix(lower, "https://") ||
			strings.HasPrefix(lower, "http://") ||
			strings.HasPrefix(lower, "/") ||
			strings.HasPrefix(lower, "blob:") ||
			strings.HasPrefix(lower, "data:image/webp;base64,") ||
			strings.HasPrefix(lower, "data:image/svg+xml") ||
			strings.HasPrefix(lower, "data:application/pdf;base64,")
	})
	_ = v.RegisterValidation("enum", func(fl validator.FieldLevel) bool {
		key := fl.Param()
		field := fl.Field()
		switch field.Kind() {
		case reflect.String:
			return IsEnumValue(key, field.String())
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return IsEnumValue(key, strconv.FormatInt(field.Int(), 10))
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			return IsEnumValue(key, strconv.FormatUint(field.Uint(), 10))
		default:
			return false
		}
	})
	return StrictValidator{validate: v}
}

func (sv StrictValidator) ValidateStruct(dst any) (ProblemDetails, bool) {
	err := sv.validate.Struct(dst)
	if err == nil {
		return ProblemDetails{}, false
	}

	var valErrs validator.ValidationErrors
	if !errors.As(err, &valErrs) {
		return ProblemDetails{
			Type:   "https://sewerp.app/errors/validation_failed",
			Title:  "Validation Failed",
			Status: fiber.StatusUnprocessableEntity,
			Detail: "Request validation failed.",
			Code:   "VALIDATION_FAILED",
		}, true
	}

	params := make([]InvalidParam, 0, len(valErrs))
	for _, fe := range valErrs {
		params = append(params, InvalidParam{
			Name:   formatNamespace(fe.Namespace()),
			Reason: formatTagReason(fe),
		})
	}

	return ProblemDetails{
		Type:          "https://sewerp.app/errors/validation_failed",
		Title:         "Validation Failed",
		Status:        fiber.StatusUnprocessableEntity,
		Detail:        params[0].Reason,
		Code:          "VALIDATION_FAILED",
		InvalidParams: params,
	}, true
}

// ValidateAllowedQueryParams rejects any query parameter not in the endpoint allowlist.
func ValidateAllowedQueryParams(c *fiber.Ctx, allowed map[string]struct{}) (ProblemDetails, bool) {
	queries := c.Queries()
	for k := range queries {
		if _, ok := allowed[k]; !ok {
			return ProblemDetails{
				Type:   "https://sewerp.app/errors/validation_failed",
				Title:  "Validation Failed",
				Status: fiber.StatusUnprocessableEntity,
				Detail: fmt.Sprintf("Query parameter %q is not allowed.", k),
				Code:   "UNKNOWN_QUERY_PARAM",
				InvalidParams: []InvalidParam{{
					Name:   k,
					Reason: "unknown query parameter",
				}},
			}, true
		}
	}
	return ProblemDetails{}, false
}
