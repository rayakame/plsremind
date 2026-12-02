package core

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"net/http"
	"runtime"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"

	"github.com/rayakame/plsremind/hub/internal/api"
)

const (
	argonMemory  = 19456
	argonTime    = 2
	argonThreads = 1
	argonKeyLen  = 32
	argonSaltLen = 16
	// Passwords are at most 256 characters, which UTF-8 fits in 1024 bytes.
	maxPasswordBytes = 1024
)

// Each hash takes argonMemory KiB, so unlimited parallel logins would run the hub out of memory.
var (
	passwordSlots = make(chan struct{}, max(2, runtime.GOMAXPROCS(0)))
	passwordWait  = 5 * time.Second
)

func takePasswordSlot(ctx context.Context) (release func(), err error) {
	wait := time.NewTimer(passwordWait)
	defer wait.Stop()
	select {
	case passwordSlots <- struct{}{}:
		return func() { <-passwordSlots }, nil
	case <-ctx.Done():
	case <-wait.C:
	}
	return nil, api.NewError(http.StatusServiceUnavailable, "busy", "Too many logins at once. Try again in a moment.")
}

// HashPassword returns an Argon2id hash in PHC string format.
func HashPassword(ctx context.Context, pw string) (string, error) {
	release, err := takePasswordSlot(ctx)
	if err != nil {
		return "", err
	}
	defer release()
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := argon2.IDKey([]byte(pw), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemory, argonTime, argonThreads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key)), nil
}

// VerifyPassword reports whether pw matches the hash; it fails only when the hub is too busy to check.
func VerifyPassword(ctx context.Context, phc, pw string) (bool, error) {
	parts := strings.Split(phc, "$")
	if len(parts) != 6 || parts[1] != "argon2id" || len(pw) > maxPasswordBytes {
		return false, nil
	}
	var version int
	var memory, iterations uint32
	var threads uint8
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, nil
	}
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &threads); err != nil {
		return false, nil
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, nil
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, nil
	}
	release, err := takePasswordSlot(ctx)
	if err != nil {
		return false, err
	}
	defer release()
	got := argon2.IDKey([]byte(pw), salt, iterations, memory, threads, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}
