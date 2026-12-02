package account_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rayakame/plsremind/hub/internal/testkit"
)

func TestSetupNeedsTheCodeWhenTheInstanceHasOne(t *testing.T) {
	e := testkit.NewWith(t, func(d *testkit.Deps) { d.Cfg.SetupToken = "s3cret-code" })
	info := e.Do(t, "GET", "/info", nil)
	require.True(t, info.Get("setup_required").Bool())
	require.True(t, info.Get("setup_token_required").Bool())

	for _, token := range []string{"", "wrong", "s3cret-cod"} {
		r := e.Do(t, "POST", "/setup", J{"username": "root", "password": testkit.Password, "setup_token": token})
		require.Equal(t, 403, r.Status, token)
		require.Equal(t, "invalid_setup_token", r.Get("error.code").String(), token)
	}
	require.True(t, e.Do(t, "GET", "/info", nil).Get("setup_required").Bool(), "a refused setup creates nobody")

	r := e.Do(t, "POST", "/setup", J{"username": "root", "password": testkit.Password, "setup_token": "s3cret-code"})
	require.Equal(t, 201, r.Status)
	info = e.Do(t, "GET", "/info", nil)
	require.False(t, info.Get("setup_required").Bool())
	require.False(t, info.Get("setup_token_required").Bool())
}

func TestSetupWithoutACodeOnAnInstanceWithoutOne(t *testing.T) {
	e := testkit.New(t)
	require.False(t, e.Do(t, "GET", "/info", nil).Get("setup_token_required").Bool())
	require.Equal(t, 201, e.Do(t, "POST", "/setup", J{"username": "root", "password": testkit.Password}).Status)
}
