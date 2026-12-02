package todo_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rayakame/plsremind/hub/internal/testkit"
)

func TestDueTimesStayWithinTheCalendarTheHubCanWrite(t *testing.T) {
	u := testkit.New(t).User(t, "mia")
	for field, value := range map[string]string{
		"due_at":   "9999-12-31T23:00:00Z",
		"due_date": "9999-12-31",
	} {
		r := u.Do(t, "POST", "/users/@me/items", J{"title": "x", field: value})
		require.Equal(t, 422, r.Status, field)
		require.NotEmpty(t, r.Get("error.fields."+field).String(), field)
	}
	for field, value := range map[string]string{
		"due_at":   "1969-12-31T23:00:00Z",
		"due_date": "0001-01-01",
	} {
		require.Equal(t, 422, u.Do(t, "POST", "/users/@me/items", J{"title": "x", field: value}).Status, field)
	}
	require.Equal(t, 201, u.Do(t, "POST", "/users/@me/items", J{"title": "x", "due_date": "8999-12-31"}).Status)
	require.Equal(t, 201, u.Do(t, "POST", "/users/@me/items", J{"title": "x", "due_at": "1970-01-01T00:00:00Z"}).Status)
}

func TestReminderTimesStayWithinTheCalendarTheHubCanWrite(t *testing.T) {
	u := testkit.New(t).User(t, "mia")
	id := u.Do(t, "POST", "/users/@me/items", J{"title": "x"}).Get("id").String()
	for _, body := range []J{{"at": "9999-06-01T00:00:00Z"}, {"in": "3000000d"}} {
		r := u.Do(t, "POST", "/users/@me/items/"+id+"/reminders", body)
		require.Equal(t, 422, r.Status, body)
	}
}
