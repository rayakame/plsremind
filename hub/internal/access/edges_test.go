package access_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/rayakame/plsremind/hub/internal/core"
	"github.com/rayakame/plsremind/hub/internal/testkit"
)

func TestPasswordLoginsAreNoProviderForApps(t *testing.T) {
	e := testkit.New(t)
	r := e.Admin(t).Do(t, "POST", "/admin/connections", J{"name": "Bot", "provider": "password"})
	require.Equal(t, 422, r.Status)
	require.NotEmpty(t, r.Get("error.fields.provider").String())
}

func TestAPasswordAppFromBeforeTheRuleGetsNoAccess(t *testing.T) {
	e := testkit.New(t)
	e.User(t, "mia")
	plain, hash := core.NewToken(core.PrefixConnection)
	_, err := e.Pool.Exec(context.Background(),
		`INSERT INTO connections (id, name, provider, token_hash, enabled, created_at) VALUES ($1, 'Old', 'password', $2, true, $3)`,
		uuid.Must(uuid.NewV7()), hash, e.Clock.Now())
	require.NoError(t, err)
	require.Equal(t, 401, e.Do(t, "GET", "/connection/users/lookup?external_id=mia", nil, testkit.Bearer(plain)).Status)
}
