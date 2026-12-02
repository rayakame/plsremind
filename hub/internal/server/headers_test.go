package server_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rayakame/plsremind/hub/internal/testkit"
)

func TestAPIAnswersAreNeverTakenForPages(t *testing.T) {
	e := testkit.New(t)
	mia := e.User(t, "mia")
	for _, r := range []*testkit.Resp{
		e.Do(t, "GET", "/info", nil),
		e.Do(t, "GET", "/nope", nil, testkit.NoContract()),
		mia.Do(t, "GET", "/users/@me", nil),
	} {
		require.Equal(t, "nosniff", r.Header.Get("X-Content-Type-Options"))
		require.Equal(t, "default-src 'none'; frame-ancestors 'none'; sandbox", r.Header.Get("Content-Security-Policy"))
	}
}
