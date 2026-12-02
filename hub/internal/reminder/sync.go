package reminder

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rayakame/plsremind/hub/internal/api"
	"github.com/rayakame/plsremind/hub/internal/store"
	"github.com/rayakame/plsremind/hub/internal/store/sqlc"
)

func sinceMidnight(t pgtype.Time) time.Duration {
	return time.Duration(t.Microseconds) * time.Microsecond
}

// QuietOf returns the user's quiet window, or nil when quiet hours are off.
func QuietOf(u sqlc.User) *Quiet {
	if !u.QuietStart.Valid || !u.QuietEnd.Valid {
		return nil
	}
	return &Quiet{Start: sinceMidnight(u.QuietStart), End: sinceMidnight(u.QuietEnd)}
}

// LocationOf returns the user's time zone. The name was validated when it was set.
func LocationOf(u sqlc.User) *time.Location {
	loc, err := time.LoadLocation(u.Timezone)
	if err != nil {
		return time.UTC
	}
	return loc
}

// scheduleInputs gathers everything that decides the reminder times of the
// given open items of user, with one query per kind of row however many items there are.
func scheduleInputs(ctx context.Context, q *sqlc.Queries, user sqlc.User, rows []sqlc.Item) (map[uuid.UUID]ScheduleInput, error) {
	ids := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	dues, err := q.ListAllDayDue(ctx, ids)
	if err != nil {
		return nil, err
	}
	dueOf := make(map[uuid.UUID]time.Time, len(dues))
	for _, d := range dues {
		dueOf[d.ID] = d.Due
	}
	plans := map[string]Plan{}
	for priority, plan := range DefaultPlans {
		plans[priority] = plan
	}
	stored, err := q.ListReminderPlans(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	for _, p := range stored {
		plan := Plan{FollowUp: p.FollowUp}
		for _, seconds := range p.BeforeSeconds {
			plan.Before = append(plan.Before, time.Duration(seconds)*time.Second)
		}
		plans[p.Priority] = plan
	}
	manual, err := q.ListManualRemindersForItems(ctx, ids)
	if err != nil {
		return nil, err
	}
	manualOf := map[uuid.UUID][]Manual{}
	for _, m := range manual {
		manualOf[m.ItemID] = append(manualOf[m.ItemID], Manual{ID: m.ID, At: m.RemindAt})
	}

	quiet, loc := QuietOf(user), LocationOf(user)
	inputs := make(map[uuid.UUID]ScheduleInput, len(rows))
	for _, row := range rows {
		in := ScheduleInput{Open: true, Due: row.DueAt, Quiet: quiet, Loc: loc, Manual: manualOf[row.ID]}
		if due, ok := dueOf[row.ID]; ok {
			in.Due = &due
		}
		chosen := plans[row.Priority]
		in.Before, in.FollowUp = chosen.Before, chosen.FollowUp
		if row.ReminderOverride != nil {
			var override struct {
				Mode   string   `json:"mode"`
				Before []string `json:"before"`
			}
			if err := json.Unmarshal(row.ReminderOverride, &override); err != nil {
				return nil, err
			}
			switch override.Mode {
			case "off":
				in.Off = true
			case "custom":
				in.Before = nil
				for _, raw := range override.Before {
					offset, err := api.ParseDuration(raw)
					if err != nil {
						return nil, err
					}
					in.Before = append(in.Before, offset)
				}
			}
		}
		inputs[row.ID] = in
	}
	return inputs, nil
}

func scheduleKey(kind string, scheduledFor time.Time) string {
	return kind + " " + scheduledFor.UTC().Format(time.RFC3339Nano)
}

// SyncItem brings the schedule of one item in line with what the item, the
// user's plan and their quiet hours now say. It runs in the transaction that
// changed any of those.
//
// A reminder is scheduled if the moment it is meant for is still ahead, or if
// it was already scheduled and has not gone out: quiet hours can hold a
// reminder past its moment, and it must survive an edit in that time. What
// went out before is never scheduled again, and a moment that had passed
// before the reminder ever existed is not made up.
func SyncItem(ctx context.Context, q *sqlc.Queries, now time.Time, itemID uuid.UUID) error {
	row, err := q.GetItemByID(ctx, itemID)
	if store.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if row.Status != "open" {
		return q.DeleteItemSchedule(ctx, itemID)
	}
	user, err := q.GetUser(ctx, row.UserID)
	if err != nil {
		return err
	}
	return syncItems(ctx, q, now, user, []sqlc.Item{row})
}

// SyncUser rewrites the upcoming reminders of all open items of a user, after
// a change to their plans, time zone or quiet hours.
func SyncUser(ctx context.Context, q *sqlc.Queries, now time.Time, userID uuid.UUID) error {
	user, err := q.GetUser(ctx, userID)
	if err != nil {
		return err
	}
	rows, err := q.ListOpenItems(ctx, userID)
	if err != nil {
		return err
	}
	return syncItems(ctx, q, now, user, rows)
}

// syncItems does what SyncItem describes for open items of one user.
func syncItems(ctx context.Context, q *sqlc.Queries, now time.Time, user sqlc.User, rows []sqlc.Item) error {
	if len(rows) == 0 {
		return nil
	}
	inputs, err := scheduleInputs(ctx, q, user, rows)
	if err != nil {
		return err
	}
	ids := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	existing, err := q.ListItemSchedules(ctx, ids)
	if err != nil {
		return err
	}
	existingOf := map[uuid.UUID][]sqlc.ScheduledReminder{}
	for _, e := range existing {
		existingOf[e.ItemID] = append(existingOf[e.ItemID], e)
	}
	handled, err := q.ListHandledReminders(ctx, ids)
	if err != nil {
		return err
	}
	done := map[uuid.UUID]map[string]bool{}
	for _, h := range handled {
		if done[h.ItemID] == nil {
			done[h.ItemID] = map[string]bool{}
		}
		done[h.ItemID][scheduleKey(h.Kind, h.ScheduledFor)] = true
	}

	var obsolete []uuid.UUID
	var inserts []sqlc.InsertScheduledRemindersParams
	for _, row := range rows {
		planned := ComputeAll(inputs[row.ID])
		wanted := make(map[string]bool, len(planned))
		for _, p := range planned {
			wanted[scheduleKey(string(p.Kind), p.For)] = true
		}
		// Rows whose time has come belong to the ticker and stay, unless the item no
		// longer has that reminder at all, as after its deadline was moved.
		scheduled := map[string]bool{}
		waiting := map[string]bool{}
		for _, e := range existingOf[row.ID] {
			k := scheduleKey(e.Kind, e.ScheduledFor)
			scheduled[k] = true
			switch {
			case e.FireAt.After(now):
			case wanted[k]:
				waiting[k] = true
			default:
				obsolete = append(obsolete, e.ID)
			}
		}
		for _, p := range planned {
			k := scheduleKey(string(p.Kind), p.For)
			if done[row.ID][k] || waiting[k] {
				continue
			}
			if !p.For.After(now) && !scheduled[k] {
				continue
			}
			params := sqlc.InsertScheduledRemindersParams{
				ID:           uuid.Must(uuid.NewV7()),
				ItemID:       row.ID,
				UserID:       row.UserID,
				Kind:         string(p.Kind),
				FireAt:       p.At,
				ScheduledFor: p.For,
			}
			switch p.Kind {
			case KindBefore:
				seconds := int32(p.Offset / time.Second)
				params.OffsetSeconds = &seconds
			case KindManual:
				params.ManualID = &p.ManualID
			}
			inserts = append(inserts, params)
		}
	}

	if err := q.DeleteScheduledReminders(ctx, obsolete); err != nil {
		return err
	}
	if err := q.DeleteFutureSchedules(ctx, sqlc.DeleteFutureSchedulesParams{ItemIds: ids, Now: now}); err != nil {
		return err
	}
	if len(inserts) == 0 {
		return nil
	}
	_, err = q.InsertScheduledReminders(ctx, inserts)
	return err
}
