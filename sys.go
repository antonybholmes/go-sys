package sys

import (
	"cmp"
	"encoding/base64"
	"strconv"
	"strings"
	"time"
	"unsafe"

	"uuid"

	"github.com/antonybholmes/go-sys/log"
	gonanoid "github.com/matoous/go-nanoid/v2"
)

const (
	DefaultNanoIdAlphabet = "0123456789abcdefghijklmnopqrstuvwxyz"
	DefaultNanoIdLength   = 12
)

// Wraps a function that returns a value and an error,
// panicking if the error is non-nil. This can reduce
// boilerplate error handling in cases where failure is not an option.
func Must[T any](v T, err error) T {
	if err != nil {
		log.Fatal().Msgf("must failed: %v", err)
	}
	return v
}

// // panics on error for functions that return only error
// func VoidMust(err error) {
// 	if err != nil {
// 		log.Fatal().Msgf("void must failed: %v", err)
// 	}

// }

func Map[T, U any](ts []T, f func(T) U) []U {
	us := make([]U, len(ts))
	for i := range ts {
		us[i] = f(ts[i])
	}
	return us
}

func UUIDV7() string {
	return uuid.NewV7().String()

}

func B64Uuid() string {
	uuid := uuid.New()
	b := (*[]byte)(unsafe.Pointer(&uuid))
	return base64.RawURLEncoding.EncodeToString(*b)
}

func DecodeB64Uuid(id string) (*uuid.UUID, error) {
	dec, err := base64.RawURLEncoding.DecodeString(id)
	if err != nil {
		return nil, err
	}

	decID := uuid.UUID(dec)

	return &decID, nil
}

// Generates a 12 char random id, which can used as guid for
// most purposes. It's good enough for Planetscale
// https://planetscale.com/blog/why-we-chose-nanoids-for-planetscales-api
func NanoId() string {
	id, err := gonanoid.Generate(DefaultNanoIdAlphabet, DefaultNanoIdLength)

	if err != nil {
		id = ""
	}

	return id
}

func IsValidUUID(u string) bool {
	_, err := uuid.Parse(u)
	return err == nil
}

// Replace runs of spaces, tabs, newlines with a single space
func NormalizeSpaces(s string) string {
	var b strings.Builder
	inSpace := false

	for _, r := range s {
		if r == ' ' || r == '\t' || r == '\r' || r == '\n' {
			if !inSpace {
				b.WriteRune(' ')
				inSpace = true
			}
		} else {
			b.WriteRune(r)
			inSpace = false
		}
	}

	return b.String()
}

func MinDuration(a, b time.Duration) time.Duration {
	if a < b {
		return a
	}

	return b
}

// Atoi converts a string to int, ignoring commas
func Atoi(s string) (int, error) {
	return strconv.Atoi(strings.ReplaceAll(s, ",", ""))
}

func IsLetter(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func IsUpperLetter(b byte) bool {
	return b >= 'A' && b <= 'Z'
}

func IsDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

// Clamp clamps x between x1 and x2.
func Clamp[T cmp.Ordered](x, x1, x2 T) T {
	return max(min(x, x2), x1)
}
