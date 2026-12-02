package reminder_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/rayakame/plsremind/hub/internal/testkit"
)

// Rewriting every open item's schedule happens inside one request; it has to stay quick even for a full account.
// The bound is loose for -race; a round trip per item takes over 10 seconds even without it.
func TestAProfileChangeReschedulesManyItemsQuickly(t *testing.T) {
	e := testkit.New(t)
	u := e.User(t, "mia")
	one := u.Do(t, "POST", "/users/@me/items", J{"title": "x", "due_at": "2027-01-15T12:00:00Z", "priority": "high"}).Get("id").String()
	perItem := len(e.Schedule(t, one))
	require.Positive(t, perItem)

	_, err := e.Pool.Exec(context.Background(), `INSERT INTO items (id, user_id, list_id, title, priority, due_at, created_at, updated_at)
		SELECT gen_random_uuid(), l.user_id, l.id, 'x' || g, 'high', '2027-01-15T12:00:00Z', now(), now()
		FROM lists l, generate_series(1, 1999) g WHERE l.user_id = $1 AND l.is_inbox`, u.UserID)
	require.NoError(t, err)

	start := time.Now()
	require.Equal(t, 200, u.Do(t, "PATCH", "/users/@me", J{"quiet_hours": J{"start": "22:00", "end": "07:00"}}).Status)
	require.Less(t, time.Since(start), 30*time.Second)

	var rows int
	require.NoError(t, e.Pool.QueryRow(context.Background(), `SELECT count(*) FROM scheduled_reminders WHERE user_id = $1`, u.UserID).Scan(&rows))
	require.Equal(t, 2000*len(e.Schedule(t, one)), rows)
}
