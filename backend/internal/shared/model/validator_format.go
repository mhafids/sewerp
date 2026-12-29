package model

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/go-playground/validator/v10"
)

func formatNamespace(ns string) string {
	// Strip root struct name
	if idx := strings.IndexByte(ns, '.'); idx != -1 {
		ns = ns[idx+1:]
	}
	// Convert Addresses[0].PostalCode -> addresses.0.postal_code
	ns = strings.ReplaceAll(ns, "[", ".")
	ns = strings.ReplaceAll(ns, "]", "")
	parts := strings.Split(ns, ".")
	for i, p := range parts {
		parts[i] = toSnakeCase(p)
	}
	return strings.Join(parts, ".")
}

func toSnakeCase(s string) string {
	runes := []rune(s)
	var b strings.Builder
	for i, r := range runes {
		if unicode.IsUpper(r) && i > 0 {
			prev := runes[i-1]
			nextLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
			if unicode.IsLower(prev) || unicode.IsDigit(prev) || (unicode.IsUpper(prev) && nextLower) {
				b.WriteByte('_')
			}
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

func formatTagReason(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", toSnakeCase(fe.Field()))
	case "min":
		return fmt.Sprintf("%s must be at least %s", toSnakeCase(fe.Field()), fe.Param())
	case "max":
		return fmt.Sprintf("%s must be at most %s", toSnakeCase(fe.Field()), fe.Param())
	case "email":
		return "invalid email format"
	case "id_phone":
		return "invalid Indonesian phone number (e.g. 081234567890)"
	case "postal_5":
		return "postal_code must be 5 digits"
	case "no_ctrl":
		return "contains disallowed control characters"
	case "enum":
		return EnumReason(fe.Param())
	case "uuidv7":
		return "must be a valid UUIDv7"
	case "pl_code":
		return "code must start with PL followed by uppercase base32 characters"
	case "sku_code":
		return "sku may only contain letters, numbers, dots, underscores, or hyphens (2-40 chars)"
	case "safe_filename":
		return "file_name contains disallowed path or control characters"
	case "safe_mockup_url":
		return "url scheme is not allowed"
	default:
		return fmt.Sprintf("failed %s validation", fe.Tag())
	}
}
