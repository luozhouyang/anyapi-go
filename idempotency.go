package anyapi

import (
	"crypto/rand"
	"fmt"
)

const maxIdempotencyKeyBytes = 255

func generateIdempotencyKey() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", &AnyAPIError{Message: "generate idempotency key: " + err.Error(), Status: 0}
	}
	// RFC 4122 version 4 UUID layout.
	bytes[6] = (bytes[6] & 0x0f) | 0x40
	bytes[8] = (bytes[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", bytes[0:4], bytes[4:6], bytes[6:8], bytes[8:10], bytes[10:16]), nil
}

func validateIdempotencyKey(key string) error {
	if len(key) == 0 || len(key) > maxIdempotencyKeyBytes {
		return &AnyAPIError{Message: "idempotencyKey must be 1-255 bytes of visible ASCII (0x21-0x7e)", Status: 0}
	}
	for i := 0; i < len(key); i++ {
		if key[i] < 0x21 || key[i] > 0x7e {
			return &AnyAPIError{Message: "idempotencyKey must be 1-255 bytes of visible ASCII (0x21-0x7e)", Status: 0}
		}
	}
	return nil
}

func pageIdempotencyKey(key string, pageNumber int) (string, error) {
	if err := validateIdempotencyKey(key); err != nil {
		return "", err
	}
	suffix := fmt.Sprintf("-p%d", pageNumber)
	if len(suffix) >= maxIdempotencyKeyBytes {
		return "", &AnyAPIError{Message: "pagination page number is too large for an idempotency key", Status: 0}
	}
	prefixLength := maxIdempotencyKeyBytes - len(suffix)
	if len(key) > prefixLength {
		key = key[:prefixLength]
	}
	return key + suffix, nil
}
