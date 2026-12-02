package reminder_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/rayakame/plsremind/hub/internal/reminder"
)

// On the night the clocks go back, 01:10 happens twice; the second time the window must still end ahead.
func TestQuietHoursEndAheadInTheRepeatedHour(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	require.NoError(t, err)
	quiet := &reminder.Quiet{Start: 22 * time.Hour, End: time.Hour + 30*time.Minute}
	for at, want := range map[string]string{
		"2026-11-01T05:10:00Z": "2026-11-01T05:30:00Z",
		"2026-11-01T06:10:00Z": "2026-11-01T06:30:00Z",
	} {
		now, err := time.Parse(time.RFC3339, at)
		require.NoError(t, err)
		end, quietNow := reminder.QuietUntil(quiet, ny, now)
		require.True(t, quietNow, at)
		require.Equal(t, want, end.UTC().Format(time.RFC3339), at)
	}
}
