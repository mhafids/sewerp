package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
)

const (
	DEKSize   = 32
	NonceSize = 12
)

var (
	ErrUnknownKEKVersion = errors.New("unknown KEK version")
	ErrInvalidCiphertext = errors.New("invalid or tampered ciphertext")
)

// EnvelopeCrypto implements AES-256-GCM envelope encryption using per-record DEKs wrapped by versioned KEKs.
type EnvelopeCrypto struct {
	keks         map[int16][]byte
	activeKEKVer int16
}

func NewEnvelopeCrypto(keks map[int16][]byte, activeKEKVer int16) (EnvelopeCrypto, error) {
	if len(keks) == 0 {
		return EnvelopeCrypto{}, errors.New("at least one KEK is required")
	}
	if _, ok := keks[activeKEKVer]; !ok {
		return EnvelopeCrypto{}, ErrUnknownKEKVersion
	}
	copied := make(map[int16][]byte, len(keks))
	for v, k := range keks {
		if len(k) != DEKSize {
			return EnvelopeCrypto{}, fmt.Errorf("KEK v%d must be 32 bytes", v)
		}
		buf := make([]byte, DEKSize)
		copy(buf, k)
		copied[v] = buf
	}
	return EnvelopeCrypto{
		keks:         copied,
		activeKEKVer: activeKEKVer,
	}, nil
}

func (e EnvelopeCrypto) ActiveKEKVersion() int16 {
	return e.activeKEKVer
}

// GenerateDEK creates a cryptographically random 32-byte AES-256 Data Encryption Key.
func (e EnvelopeCrypto) GenerateDEK() ([]byte, error) {
	dek := make([]byte, DEKSize)
	if _, err := io.ReadFull(rand.Reader, dek); err != nil {
		return nil, fmt.Errorf("generate DEK: %w", err)
	}
	return dek, nil
}

// WrapDEK encrypts a DEK using the active KEK with AAD binding to customerID and KEK version, returning base64.
func (e EnvelopeCrypto) WrapDEK(dek []byte, customerID string) (string, int16, error) {
	kek, ok := e.keks[e.activeKEKVer]
	if !ok {
		return "", 0, ErrUnknownKEKVersion
	}
	aad := []byte(fmt.Sprintf("%s:dek:v%d", customerID, e.activeKEKVer))
	wrapped, err := encryptGCM(kek, dek, aad)
	if err != nil {
		return "", 0, fmt.Errorf("wrap DEK: %w", err)
	}
	return base64.StdEncoding.EncodeToString(wrapped), e.activeKEKVer, nil
}

// UnwrapDEK decrypts a base64-encoded wrapped DEK using the specified KEK version and AAD.
func (e EnvelopeCrypto) UnwrapDEK(wrappedDEKB64 string, kekVersion int16, customerID string) ([]byte, error) {
	kek, ok := e.keks[kekVersion]
	if !ok {
		return nil, ErrUnknownKEKVersion
	}
	wrappedDEK, err := base64.StdEncoding.DecodeString(wrappedDEKB64)
	if err != nil {
		return nil, ErrInvalidCiphertext
	}
	aad := []byte(fmt.Sprintf("%s:dek:v%d", customerID, kekVersion))
	dek, err := decryptGCM(kek, wrappedDEK, aad)
	if err != nil {
		return nil, ErrInvalidCiphertext
	}
	return dek, nil
}

// EncryptField encrypts plaintext using the provided DEK and field-specific AAD, returning base64.
func (e EnvelopeCrypto) EncryptField(dek []byte, plaintext string, aad string) (string, error) {
	ct, err := encryptGCM(dek, []byte(plaintext), []byte(aad))
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(ct), nil
}

// DecryptField decrypts a base64-encoded ciphertext using the provided DEK and field-specific AAD.
func (e EnvelopeCrypto) DecryptField(dek []byte, ciphertextB64 string, aad string) (string, error) {
	ciphertext, err := base64.StdEncoding.DecodeString(ciphertextB64)
	if err != nil {
		return "", ErrInvalidCiphertext
	}
	pt, err := decryptGCM(dek, ciphertext, []byte(aad))
	if err != nil {
		return "", ErrInvalidCiphertext
	}
	return string(pt), nil
}

// ZeroBytes scrubs sensitive key material from memory.
func ZeroBytes(b []byte) {
	clear(b)
}

func encryptGCM(key, plaintext, aad []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, NonceSize)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	sealed := gcm.Seal(nonce, nonce, plaintext, aad)
	return sealed, nil
}

func decryptGCM(key, payload, aad []byte) ([]byte, error) {
	if len(payload) < NonceSize+16 {
		return nil, ErrInvalidCiphertext
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := payload[:NonceSize]
	ciphertext := payload[NonceSize:]
	pt, err := gcm.Open(nil, nonce, ciphertext, aad)
	if err != nil {
		return nil, ErrInvalidCiphertext
	}
	return pt, nil
}
