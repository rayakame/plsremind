package todo_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rayakame/plsremind/hub/internal/testkit"
)

func limitOpenItems(n int) func(d *testkit.Deps) {
	return func(d *testkit.Deps) { d.Cfg.MaxOpenItems = n }
}

func TestOpenItemsStopAtTheLimit(t *testing.T) {
	u := testkit.NewWith(t, limitOpenItems(2)).User(t, "mia")
	for _, title := range []string{"a", "b"} {
		require.Equal(t, 201, u.Do(t, "POST", "/users/@me/items", J{"title": title}).Status)
	}
	r := u.Do(t, "POST", "/users/@me/items", J{"title": "c"})
	require.Equal(t, 409, r.Status)
	require.Equal(t, "item_limit", r.Get("error.code").String())
}

func TestDoneItemsDoNotCountTowardsTheLimit(t *testing.T) {
	u := testkit.NewWith(t, limitOpenItems(1)).User(t, "mia")
	id := u.Do(t, "POST", "/users/@me/items", J{"title": "a"}).Get("id").String()
	require.Equal(t, 200, u.Do(t, "PATCH", "/users/@me/items/"+id, J{"status": "done"}).Status)
	require.Equal(t, 201, u.Do(t, "POST", "/users/@me/items", J{"title": "b"}).Status)

	r := u.Do(t, "PATCH", "/users/@me/items/"+id, J{"status": "open"})
	require.Equal(t, 409, r.Status)
	require.Equal(t, "item_limit", r.Get("error.code").String())
	require.Equal(t, 200, u.Do(t, "PATCH", "/users/@me/items/"+id, J{"title": "still done"}).Status)
}

func TestTheItemLimitIsPerUser(t *testing.T) {
	e := testkit.NewWith(t, limitOpenItems(1))
	mia, noah := e.User(t, "mia"), e.User(t, "noah")
	require.Equal(t, 201, mia.Do(t, "POST", "/users/@me/items", J{"title": "a"}).Status)
	require.Equal(t, 201, noah.Do(t, "POST", "/users/@me/items", J{"title": "a"}).Status)
}

func TestNoItemLimitWhenItIsZero(t *testing.T) {
	u := testkit.NewWith(t, limitOpenItems(0)).User(t, "mia")
	for _, title := range []string{"a", "b", "c"} {
		require.Equal(t, 201, u.Do(t, "POST", "/users/@me/items", J{"title": title}).Status)
	}
}
