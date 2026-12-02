package gateway_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/rayakame/plsremind/hub/internal/gateway"
	"github.com/rayakame/plsremind/hub/internal/testkit"
)

func TestAnEventTooLargeToKeepEndsTheResume(t *testing.T) {
	e := testkit.NewWith(t, func(d *testkit.Deps) { d.Gateway.SessionBufferBytes = 2048 })
	mia := e.User(t, "mia")
	token := personalToken(t, mia)
	gw := e.Gateway(t, token, "items")
	gw.Expect(t, "user.sync")
	gw.Close()
	mia.Do(t, "POST", "/users/@me/items", J{"title": "x", "note": strings.Repeat("n", 5000)})
	time.Sleep(100 * time.Millisecond)

	back := e.ResumeGateway(t, token, gw.SessionID, gw.LastSeq)
	require.Equal(t, gateway.OpInvalidSession, back.NextOp(t).Op)
}

func TestTheHubKeepsNoMoreThanItsBudgetForResuming(t *testing.T) {
	e := testkit.NewWith(t, func(d *testkit.Deps) { d.Gateway.BufferBudget = 4096 })
	mia := e.User(t, "mia")
	token := personalToken(t, mia)
	gw := e.Gateway(t, token, "items")
	gw.Expect(t, "user.sync")
	gw.Close()
	for range 4 {
		mia.Do(t, "POST", "/users/@me/items", J{"title": "x", "note": strings.Repeat("n", 1500)})
	}
	time.Sleep(100 * time.Millisecond)

	back := e.ResumeGateway(t, token, gw.SessionID, gw.LastSeq)
	require.Equal(t, gateway.OpInvalidSession, back.NextOp(t).Op)
}

func TestAnExpiredSessionGivesBackItsShareOfTheBudget(t *testing.T) {
	e := testkit.NewWith(t, func(d *testkit.Deps) {
		d.Gateway.BufferBudget = 6000
		d.Gateway.SessionTTL = time.Second
	})
	mia := e.User(t, "mia")
	token := personalToken(t, mia)
	first := e.Gateway(t, token, "items")
	first.Expect(t, "user.sync")
	first.Close()
	for range 2 {
		mia.Do(t, "POST", "/users/@me/items", J{"title": "x", "note": strings.Repeat("n", 1500)})
	}
	time.Sleep(e.Deps.Gateway.SessionTTL + 600*time.Millisecond)

	second := e.Gateway(t, token, "items")
	second.Expect(t, "user.sync")
	second.Close()
	for range 2 {
		mia.Do(t, "POST", "/users/@me/items", J{"title": "x", "note": strings.Repeat("n", 1500)})
	}
	time.Sleep(100 * time.Millisecond)

	back := e.ResumeGateway(t, token, second.SessionID, second.LastSeq)
	back.Expect(t, "item.created")
	back.Expect(t, "item.created")
}
