package account_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/rayakame/plsremind/hub/internal/testkit"
)

func TestASessionEndsNinetyDaysAfterLoginHoweverOftenItIsUsed(t *testing.T) {
	e := testkit.New(t)
	admin := e.Admin(t)
	for range 4 {
		e.Clock.Advance(22 * 24 * time.Hour)
		require.Equal(t, 200, admin.Do(t, "GET", "/users/@me", nil).Status)
	}
	e.Clock.Advance(3 * 24 * time.Hour)
	require.Equal(t, 401, admin.Do(t, "GET", "/users/@me", nil).Status)
}

func TestLoggingOutEverywhereElseKeepsOnlyThisSession(t *testing.T) {
	e := testkit.New(t)
	mia := e.User(t, "mia")
	other := sessionOf(e.Do(t, "POST", "/auth/login", J{"username": "mia", "password": testkit.Password}))
	token := mia.Do(t, "POST", "/users/@me/tokens", J{"name": "script"}).Get("token").String()

	require.Equal(t, 204, mia.Do(t, "DELETE", "/users/@me/sessions", nil).Status)
	require.Equal(t, 401, e.Do(t, "GET", "/users/@me", nil, other).Status)
	require.Equal(t, 200, mia.Do(t, "GET", "/users/@me", nil).Status)
	require.Equal(t, 200, e.Do(t, "GET", "/users/@me", nil, testkit.Bearer(token)).Status, "tokens are not sessions")
}

func TestOnlyASessionCanLogOutTheOthers(t *testing.T) {
	e := testkit.New(t)
	mia := e.User(t, "mia")
	token := mia.Do(t, "POST", "/users/@me/tokens", J{"name": "script"}).Get("token").String()
	require.Equal(t, 403, e.Do(t, "DELETE", "/users/@me/sessions", nil, testkit.Bearer(token)).Status)
	require.Equal(t, 200, mia.Do(t, "GET", "/users/@me", nil).Status)
}

func TestAFirstPasswordLogsOutEverywhereElse(t *testing.T) {
	e := testkit.New(t)
	fake := testkit.EnableProvider(t, e, "discord")
	fake.User = testkit.OAuthUser{ID: "901", Name: "Mia"}
	here := sessionOf(e.OAuthLogin(t, "discord"))
	elsewhere := sessionOf(e.OAuthLogin(t, "discord"))

	body := J{"username": "mia", "new_password": testkit.Password}
	require.Equal(t, 204, e.Do(t, "PUT", "/users/@me/password", body, here).Status)
	require.Equal(t, 401, e.Do(t, "GET", "/users/@me", nil, elsewhere).Status)
	require.Equal(t, 200, e.Do(t, "GET", "/users/@me", nil, here).Status)
}

func TestASessionFromBeforeTheCapEndsNinetyDaysAfterItsLogin(t *testing.T) {
	e := testkit.New(t)
	admin := e.Admin(t)
	// What a session the old sliding expiry kept alive looks like: logged in long ago, expiry still ahead.
	_, err := e.Pool.Exec(context.Background(), `UPDATE sessions SET created_at = $1, expires_at = $2`,
		e.Clock.Now().Add(-91*24*time.Hour), e.Clock.Now().Add(20*24*time.Hour))
	require.NoError(t, err)
	require.Equal(t, 401, admin.Do(t, "GET", "/users/@me", nil).Status)
}
