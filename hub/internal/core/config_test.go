package core_test

import (
	"encoding/base64"
	"os"
	"path/filepath"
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

func secretFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "secret")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	return path
}

func TestSecretsComeFromFiles(t *testing.T) {
	environment(t)
	key := make([]byte, 32)
	key[0] = 7
	t.Setenv("PLSREMIND_SECRET_KEY", "")
	t.Setenv("PLSREMIND_SECRET_KEY_FILE", secretFile(t, base64.StdEncoding.EncodeToString(key)+"\n"))
	t.Setenv("PLSREMIND_SETUP_TOKEN_FILE", secretFile(t, "abc\r\n"))
	t.Setenv("PLSREMIND_DATABASE_PASSWORD_FILE", secretFile(t, " pass word \n\n"))
	cfg, err := core.LoadConfig()
	require.NoError(t, err)
	require.EqualValues(t, 7, cfg.SecretKey[0])
	require.Equal(t, "abc", cfg.SetupToken)
	require.Equal(t, " pass word ", cfg.DatabasePassword)
}

func TestASecretSetTwiceIsRefused(t *testing.T) {
	environment(t)
	t.Setenv("PLSREMIND_SECRET_KEY_FILE", secretFile(t, base64.StdEncoding.EncodeToString(make([]byte, 32))))
	_, err := core.LoadConfig()
	require.ErrorContains(t, err, "PLSREMIND_SECRET_KEY and PLSREMIND_SECRET_KEY_FILE")
}

func TestAMissingSecretFileIsNamed(t *testing.T) {
	environment(t)
	t.Setenv("PLSREMIND_DATABASE_PASSWORD_FILE", filepath.Join(t.TempDir(), "absent"))
	_, err := core.LoadConfig()
	require.ErrorContains(t, err, "PLSREMIND_DATABASE_PASSWORD_FILE")
}
