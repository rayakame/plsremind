package store_test

import (
	"context"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rayakame/plsremind/hub/internal/store"
	"github.com/rayakame/plsremind/hub/internal/testkit"
)

func withoutPassword(t *testing.T, raw string) (string, string) {
	t.Helper()
	u, err := url.Parse(raw)
	require.NoError(t, err)
	password, ok := u.User.Password()
	require.True(t, ok)
	u.User = url.User(u.User.Username())
	return u.String(), password
}

func TestAPasswordFromOutsideTheURLOpensAndMigrates(t *testing.T) {
	t.Setenv("PGPASSWORD", "")
	bare, password := withoutPassword(t, testkit.New(t).DatabaseURL())

	require.NoError(t, store.Migrate(context.Background(), bare, password))
	pool, err := store.Open(context.Background(), bare, password)
	require.NoError(t, err)
	pool.Close()
}

func TestAPasswordGivenTwiceIsRefused(t *testing.T) {
	t.Setenv("PGPASSWORD", "")
	full := testkit.New(t).DatabaseURL()
	_, password := withoutPassword(t, full)

	_, err := store.Open(context.Background(), full, password)
	require.ErrorContains(t, err, "PLSREMIND_DATABASE_PASSWORD_FILE")
	err = store.Migrate(context.Background(), full, password)
	require.ErrorContains(t, err, "PLSREMIND_DATABASE_PASSWORD_FILE")

	bare, _ := withoutPassword(t, full)
	t.Setenv("PGPASSWORD", "other")
	_, err = store.Open(context.Background(), bare, password)
	require.ErrorContains(t, err, "PGPASSWORD")
}
