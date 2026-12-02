package core

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/rayakame/plsremind/hub/internal/api"
)

func fillPasswordSlots(t *testing.T) {
	t.Helper()
	for range cap(passwordSlots) {
		passwordSlots <- struct{}{}
	}
	t.Cleanup(func() {
		for range cap(passwordSlots) {
			<-passwordSlots
		}
	})
}

func wantBusy(t *testing.T, err error) {
	t.Helper()
	var apiErr *api.Error
	if !errors.As(err, &apiErr) || apiErr.Status != http.StatusServiceUnavailable {
		t.Fatalf("got %v, want a 503", err)
	}
}

func TestPasswordWorkWaitsForAFreeSlot(t *testing.T) {
	hash, err := HashPassword(context.Background(), "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	fillPasswordSlots(t)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	_, err = HashPassword(ctx, "correct horse")
	wantBusy(t, err)
	_, err = VerifyPassword(ctx, hash, "correct horse")
	wantBusy(t, err)
}

func TestPasswordWorkGivesUpAfterTheWait(t *testing.T) {
	defer func(wait time.Duration) { passwordWait = wait }(passwordWait)
	passwordWait = 20 * time.Millisecond
	fillPasswordSlots(t)

	start := time.Now()
	_, err := HashPassword(context.Background(), "correct horse")
	wantBusy(t, err)
	if took := time.Since(start); took > time.Second {
		t.Errorf("gave up after %v", took)
	}
}

func TestPasswordWorkFreesItsSlot(t *testing.T) {
	for range cap(passwordSlots) + 1 {
		hash, err := HashPassword(context.Background(), "correct horse")
		if err != nil {
			t.Fatal(err)
		}
		ok, err := VerifyPassword(context.Background(), hash, "correct horse")
		if err != nil || !ok {
			t.Fatalf("verify: %v, %v", ok, err)
		}
	}
	if len(passwordSlots) != 0 {
		t.Errorf("%d slots still taken", len(passwordSlots))
	}
}

func TestOverlongPasswordsAreRefusedWithoutHashing(t *testing.T) {
	hash, err := HashPassword(context.Background(), "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	fillPasswordSlots(t)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	ok, err := VerifyPassword(ctx, hash, strings.Repeat("ü", 600))
	if ok || err != nil {
		t.Errorf("got %v, %v; want a plain no", ok, err)
	}
}
