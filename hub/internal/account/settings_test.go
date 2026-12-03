package account_test

import (
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rayakame/plsremind/hub/internal/testkit"
)

func TestPrivacyURLReachesEveryone(t *testing.T) {
	e := testkit.New(t)
	admin := e.Admin(t)
	require.Equal(t, "", e.Do(t, "GET", "/info", nil).Get("privacy_url").String())
	require.True(t, e.Do(t, "GET", "/info", nil).Get("privacy_url").Exists())

	s := admin.Do(t, "PATCH", "/admin/settings", J{"privacy_url": " https://example.com/privacy "})
	require.Equal(t, 200, s.Status)
	require.Equal(t, "https://example.com/privacy", s.Get("privacy_url").String())
	require.Equal(t, "https://example.com/privacy", admin.Do(t, "GET", "/admin/settings", nil).Get("privacy_url").String())
	require.Equal(t, "https://example.com/privacy", e.Do(t, "GET", "/info", nil).Get("privacy_url").String())

	s = admin.Do(t, "PATCH", "/admin/settings", J{"name": "Home"})
	require.Equal(t, "https://example.com/privacy", s.Get("privacy_url").String())

	s = admin.Do(t, "PATCH", "/admin/settings", J{"privacy_url": ""})
	require.Equal(t, 200, s.Status)
	require.Equal(t, "", e.Do(t, "GET", "/info", nil).Get("privacy_url").String())
}

func TestPrivacyURLMustBeAWebAddress(t *testing.T) {
	e := testkit.New(t)
	admin := e.Admin(t)
	for _, bad := range []string{"javascript:alert(1)", "/privacy", "example.com/privacy", "ftp://example.com/x", "http://example.com/privacy", "https://", "https://:443/privacy", "https://user@example.com/privacy", "https://example.com/" + strings.Repeat("a", 500)} {
		r := admin.Do(t, "PATCH", "/admin/settings", J{"privacy_url": bad})
		require.Equal(t, 422, r.Status, bad)
		require.NotEmpty(t, r.Get("error.fields.privacy_url").String(), bad)
	}
	require.Equal(t, "", admin.Do(t, "GET", "/admin/settings", nil).Get("privacy_url").String())
}

func TestSettingsSavedAtOnceKeepEachOther(t *testing.T) {
	e := testkit.New(t)
	admin := e.Admin(t)
	for i := range 20 {
		privacy := fmt.Sprintf("https://example.com/privacy/%d", i)
		name := fmt.Sprintf("Home %d", i)
		var wg sync.WaitGroup
		wg.Go(func() { admin.Do(t, "PATCH", "/admin/settings", J{"privacy_url": privacy}) })
		wg.Go(func() { admin.Do(t, "PATCH", "/admin/settings", J{"name": name}) })
		wg.Wait()
		got := admin.Do(t, "GET", "/admin/settings", nil)
		require.Equal(t, privacy, got.Get("privacy_url").String(), "round %d", i)
		require.Equal(t, name, got.Get("name").String(), "round %d", i)
	}
}
