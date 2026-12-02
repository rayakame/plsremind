package account_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rayakame/plsremind/hub/internal/testkit"
)

func TestAnotherSiteCannotStartALinkOnItsOwn(t *testing.T) {
	e := testkit.New(t)
	testkit.EnableProvider(t, e, "github")
	mia := e.User(t, "mia")
	for _, site := range []string{"cross-site", "same-site"} {
		r := e.OAuthStart(t, "github", "intent=link", append(mia.Opts(), testkit.Header("Sec-Fetch-Site", site))...)
		require.Equal(t, 302, r.Status, site)
		require.Equal(t, testkit.PublicURL+"/link/github", r.Header.Get("Location"), site)
		require.Empty(t, r.Cookie("plsr_oauth_state"), site)
	}
}

func TestTheDashboardStartsALink(t *testing.T) {
	e := testkit.New(t)
	testkit.EnableProvider(t, e, "github")
	mia := e.User(t, "mia")
	for _, site := range []string{"same-origin", "none", ""} {
		opts := mia.Opts()
		if site != "" {
			opts = append(opts, testkit.Header("Sec-Fetch-Site", site))
		}
		r := e.OAuthStart(t, "github", "intent=link", opts...)
		require.Equal(t, 302, r.Status, site)
		require.True(t, strings.Contains(r.Header.Get("Location"), "/authorize"), site)
	}
}

func TestAnotherSiteMayStartALogin(t *testing.T) {
	e := testkit.New(t)
	testkit.EnableProvider(t, e, "github")
	r := e.OAuthStart(t, "github", "intent=login", testkit.Header("Sec-Fetch-Site", "cross-site"))
	require.Equal(t, 302, r.Status)
	require.True(t, strings.Contains(r.Header.Get("Location"), "/authorize"))
}
