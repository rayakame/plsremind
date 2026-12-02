package core_test

import (
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rayakame/plsremind/hub/internal/core"
)

func environment(t *testing.T) {
	t.Helper()
	t.Setenv("PLSREMIND_DATABASE_URL", "postgres://localhost/plsremind")
	t.Setenv("PLSREMIND_PUBLIC_URL", "https://todo.example.com")
	t.Setenv("PLSREMIND_SECRET_KEY", base64.StdEncoding.EncodeToString(make([]byte, 32)))
}

func TestMetricsAreOffUnlessAnAddressIsSet(t *testing.T) {
	environment(t)
	t.Setenv("PLSREMIND_METRICS_ADDR", "")
	cfg, err := core.LoadConfig()
	require.NoError(t, err)
	require.Empty(t, cfg.MetricsAddr)

	t.Setenv("PLSREMIND_METRICS_ADDR", ":9090")
	cfg, err = core.LoadConfig()
	require.NoError(t, err)
	require.Equal(t, ":9090", cfg.MetricsAddr)
}

func TestOpenItemLimit(t *testing.T) {
	environment(t)
	for value, want := range map[string]int{"": 5000, "120": 120, "0": 0, " 7 ": 7} {
		t.Setenv("PLSREMIND_MAX_OPEN_ITEMS", value)
		cfg, err := core.LoadConfig()
		require.NoError(t, err, value)
		require.Equal(t, want, cfg.MaxOpenItems, value)
	}
	for _, value := range []string{"-1", "many", "1.5"} {
		t.Setenv("PLSREMIND_MAX_OPEN_ITEMS", value)
		_, err := core.LoadConfig()
		require.ErrorContains(t, err, "PLSREMIND_MAX_OPEN_ITEMS", value)
	}
}

func TestSetupToken(t *testing.T) {
	environment(t)
	t.Setenv("PLSREMIND_SETUP_TOKEN", "  abc  ")
	cfg, err := core.LoadConfig()
	require.NoError(t, err)
	require.Equal(t, "abc", cfg.SetupToken)
}
