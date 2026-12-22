package model

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// DecodeStrictJSON enforces application/json, rejects unknown fields (422), malformed JSON, and trailing tokens.
func (sv StrictValidator) DecodeStrictJSON(c *fiber.Ctx, dst any) (ProblemDetails, bool) {
	return sv.DecodeStrictJSONUnknownStatus(c, dst, fiber.StatusUnprocessableEntity)
}

// DecodeStrictJSONBadRequestOnUnknown enforces application/json and rejects unknown fields with 400 Bad Request.
func (sv StrictValidator) DecodeStrictJSONBadRequestOnUnknown(c *fiber.Ctx, dst any) (ProblemDetails, bool) {
	return sv.DecodeStrictJSONUnknownStatus(c, dst, fiber.StatusBadRequest)
}

// DecodeStrictJSONUnknownStatus enforces application/json, rejects unknown fields with the specified status, malformed JSON, and trailing tokens.
func (sv StrictValidator) DecodeStrictJSONUnknownStatus(c *fiber.Ctx, dst any, unknownFieldStatus int) (ProblemDetails, bool) {
	ct := strings.ToLower(c.Get(fiber.HeaderContentType))
	if !strings.HasPrefix(ct, "application/json") {
		return ProblemDetails{
			Type:   "https://sewerp.app/errors/unsupported_media_type",
			Title:  "Unsupported Media Type",
			Status: fiber.StatusUnsupportedMediaType,
			Detail: "Content-Type must be application/json.",
			Code:   "UNSUPPORTED_MEDIA_TYPE",
		}, true
	}

	body := c.Body()
	if len(bytes.TrimSpace(body)) == 0 {
		return ProblemDetails{
			Type:   "https://sewerp.app/errors/invalid_json",
			Title:  "Invalid JSON",
			Status: fiber.StatusBadRequest,
			Detail: "Request body cannot be empty.",
			Code:   "EMPTY_BODY",
		}, true
	}

	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		var syntaxErr *json.SyntaxError
		var typeErr *json.UnmarshalTypeError
		switch {
		case errors.As(err, &syntaxErr):
			return ProblemDetails{
				Type:   "https://sewerp.app/errors/invalid_json",
				Title:  "Malformed JSON",
				Status: fiber.StatusBadRequest,
				Detail: fmt.Sprintf("Malformed JSON at byte offset %d.", syntaxErr.Offset),
				Code:   "MALFORMED_JSON",
			}, true
		case errors.As(err, &typeErr):
			return ProblemDetails{
				Type:   "https://sewerp.app/errors/validation_failed",
				Title:  "Validation Failed",
				Status: fiber.StatusUnprocessableEntity,
				Detail: "Invalid field type in request payload.",
				Code:   "VALIDATION_FAILED",
				InvalidParams: []InvalidParam{{
					Name:   typeErr.Field,
					Reason: fmt.Sprintf("expected %s", typeErr.Type),
				}},
			}, true
		case strings.HasPrefix(err.Error(), "json: unknown field "):
			field := strings.Trim(strings.TrimPrefix(err.Error(), "json: unknown field "), `"`)
			return ProblemDetails{
				Type:   "https://sewerp.app/errors/validation_failed",
				Title:  "Validation Failed",
				Status: unknownFieldStatus,
				Detail: "Unknown fields are not permitted.",
				Code:   "UNKNOWN_FIELD",
				InvalidParams: []InvalidParam{{
					Name:   field,
					Reason: "unknown field is not allowed",
				}},
			}, true
		default:
			return ProblemDetails{
				Type:   "https://sewerp.app/errors/invalid_json",
				Title:  "Invalid JSON",
				Status: fiber.StatusBadRequest,
				Detail: "Unable to parse JSON payload.",
				Code:   "INVALID_JSON",
			}, true
		}
	}

	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return ProblemDetails{
			Type:   "https://sewerp.app/errors/invalid_json",
			Title:  "Malformed JSON",
			Status: fiber.StatusBadRequest,
			Detail: "Request body must contain a single JSON object.",
			Code:   "TRAILING_JSON",
		}, true
	}

	return sv.ValidateStruct(dst)
}
