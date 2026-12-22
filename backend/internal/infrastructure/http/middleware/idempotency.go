package middleware

import (
	"crypto/sha256"
	"errors"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	custrepo "github.com/hikuga/sewerp/backend/internal/modules/customers/repositories"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

const idempotencyTTL = 24 * time.Hour

// RequireIdempotency enforces a valid UUIDv7 Idempotency-Key header and replays cached responses.
func RequireIdempotency(repo custrepo.IdempotencyRepository) fiber.Handler {
	return func(c *fiber.Ctx) error {
		rawKey := strings.TrimSpace(c.Get("Idempotency-Key"))
		if rawKey == "" {
			return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
				Type:   "https://sewerp.app/errors/idempotency_key_missing",
				Title:  "Idempotency-Key Required",
				Status: fiber.StatusBadRequest,
				Detail: "Header Idempotency-Key (UUIDv7) wajib disertakan untuk operasi ini.",
				Code:   "IDEMPOTENCY_KEY_MISSING",
			})
		}

		key, err := sharedentities.ParseUUIDv7(rawKey)
		if err != nil {
			return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
				Type:   "https://sewerp.app/errors/idempotency_key_invalid",
				Title:  "Invalid Idempotency-Key",
				Status: fiber.StatusUnprocessableEntity,
				Detail: "Header Idempotency-Key harus berupa UUIDv7 yang valid.",
				Code:   "IDEMPOTENCY_KEY_INVALID",
			})
		}

		reqHash := computeCanonicalRequestHash(c)
		rec, isNew, err := repo.Acquire(c.UserContext(), key, c.Method(), c.Path(), reqHash, idempotencyTTL)
		if err != nil {
			switch {
			case errors.Is(err, sharedentities.ErrIdempotencyConflict):
				return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
					Type:   "https://sewerp.app/errors/idempotency_conflict",
					Title:  "Idempotency Conflict",
					Status: fiber.StatusConflict,
					Detail: "Request dengan Idempotency-Key ini sedang diproses.",
					Code:   "IDEMPOTENCY_CONFLICT",
				})
			case errors.Is(err, sharedentities.ErrIdempotencyMismatch):
				return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
					Type:   "https://sewerp.app/errors/idempotency_mismatch",
					Title:  "Idempotency Payload Mismatch",
					Status: fiber.StatusUnprocessableEntity,
					Detail: "Idempotency-Key yang sama tidak boleh digunakan untuk payload atau endpoint berbeda.",
					Code:   "IDEMPOTENCY_MISMATCH",
				})
			default:
				return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
					Type:   "https://sewerp.app/errors/internal_error",
					Title:  "Internal Server Error",
					Status: fiber.StatusInternalServerError,
					Detail: "Gagal memverifikasi idempotency key.",
					Code:   "INTERNAL_ERROR",
				})
			}
		}

		if !isNew && rec.Status == "completed" {
			c.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
			c.Set("X-Idempotency-Replayed", "true")
			return c.Status(rec.ResponseStatus).Send(rec.ResponseBody)
		}

		err = c.Next()
		status := c.Response().StatusCode()
		body := append([]byte(nil), c.Response().Body()...)

		if err != nil || status >= 500 {
			_ = repo.Release(c.UserContext(), key)
			return err
		}

		if status >= 200 && status < 300 {
			_ = repo.Complete(c.UserContext(), key, status, body)
		} else {
			_ = repo.Release(c.UserContext(), key)
		}
		return nil
	}
}

// computeCanonicalRequestHash hashes JSON/raw bodies directly, and for multipart/form-data
// computes a boundary-independent canonical digest over sorted form fields and file contents.
func computeCanonicalRequestHash(c *fiber.Ctx) []byte {
	ct := strings.ToLower(c.Get(fiber.HeaderContentType))
	if !strings.HasPrefix(ct, "multipart/form-data") {
		h := sha256.Sum256(c.Body())
		return h[:]
	}

	form, err := c.MultipartForm()
	if err != nil || form == nil {
		h := sha256.Sum256(c.Body())
		return h[:]
	}

	hasher := sha256.New()
	valKeys := make([]string, 0, len(form.Value))
	for k := range form.Value {
		valKeys = append(valKeys, k)
	}
	sort.Strings(valKeys)
	for _, k := range valKeys {
		vals := append([]string(nil), form.Value[k]...)
		sort.Strings(vals)
		for _, v := range vals {
			_, _ = hasher.Write([]byte("V:" + k + "=" + v + "\n"))
		}
	}

	fileKeys := make([]string, 0, len(form.File))
	for k := range form.File {
		fileKeys = append(fileKeys, k)
	}
	sort.Strings(fileKeys)
	for _, k := range fileKeys {
		for _, fh := range form.File[k] {
			_, _ = hasher.Write([]byte("F:" + k + ":" + fh.Filename + ":"))
			f, err := fh.Open()
			if err == nil {
				_, _ = io.Copy(hasher, f)
				_ = f.Close()
			}
			_, _ = hasher.Write([]byte("\n"))
		}
	}
	return hasher.Sum(nil)
}
