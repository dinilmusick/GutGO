package gutgo

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
)

// GenerateID returns a prefixed unique identifier.
func GenerateID(prefix string) string {
	if prefix == "" {
		prefix = "id"
	}
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%s_%d_%s", prefix, time.Now().UnixMilli(), hex.EncodeToString(b))
}

// Result represents a typed operation outcome.
type Result[T any] struct {
	OK    bool
	Value T
	Error string
}

// Success constructs a successful Result.
func Success[T any](v T) Result[T] {
	return Result[T]{OK: true, Value: v}
}

// Failure constructs a failed Result.
func Failure[T any](err string) Result[T] {
	return Result[T]{OK: false, Error: err}
}
