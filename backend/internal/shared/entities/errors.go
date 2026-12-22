package entities

import "errors"

var (
	ErrNotFound           = errors.New("resource not found")
	ErrValidation         = errors.New("validation failed")
	ErrConflict           = errors.New("resource conflict")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrForbidden          = errors.New("forbidden")
	ErrPreconditionFailed = errors.New("precondition failed")
	ErrBadGateway         = errors.New("payment gateway upstream error")
	// ErrPaymentPending dibuat saat order masih memiliki pembayaran QRIS yang
	// pending (belum dibayar, tidak di-void) sehingga pembayaran baru — apapun
	// channelnya (3rd party maupun manual transfer) — harus ditolak.
	ErrPaymentPending        = errors.New("pending payment exists")
	ErrPaginationCapExceeded = errors.New("pagination exceeds maximum deliverable limit of 1000")
	ErrIdempotencyMissing    = errors.New("Idempotency-Key header is required")
	ErrIdempotencyInvalid    = errors.New("Idempotency-Key must be a valid UUIDv7")
	ErrIdempotencyConflict   = errors.New("request with this Idempotency-Key is already processing")
	ErrIdempotencyMismatch   = errors.New("Idempotency-Key reused with different request payload")
)
