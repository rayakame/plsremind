package todo

import (
	"context"
	"encoding/json"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rayakame/plsremind/hub/internal/api"
	"github.com/rayakame/plsremind/hub/internal/reminder"
	"github.com/rayakame/plsremind/hub/internal/store"
	"github.com/rayakame/plsremind/hub/internal/store/sqlc"
)

const (
	MaxSubitems = 50

	maxTitleLen = 500
	maxNoteLen  = 10000
)

type itemInput struct {
	Title            api.Opt[string]   `json:"title"`
	Note             api.Opt[string]   `json:"note"`
	ListID           api.Opt[string]   `json:"list_id"`
	Priority         api.Opt[string]   `json:"priority"`
	DueAt            api.Opt[string]   `json:"due_at"`
	DueDate          api.Opt[string]   `json:"due_date"`
	Status           api.Opt[string]   `json:"status"`
	ReminderOverride api.Opt[Override] `json:"reminder_override"`
	// Subitems is only read when creating an item.
	Subitems []string `json:"subitems"`
}

// holdList checks the list the item should go to and keeps it from being deleted
// until the transaction ends. It must run before the item is locked: deleting a
// list locks the list first and its items second, and the same order here means
// the two can never wait on each other.
func (in itemInput) holdList(ctx context.Context, q *sqlc.Queries, userID uuid.UUID) (id uuid.UUID, valid bool, err error) {
	if !in.ListID.HasValue() {
		return uuid.Nil, true, nil
	}
	id, err = uuid.Parse(in.ListID.Val)
	if err != nil {
		return uuid.Nil, false, nil
	}
	_, err = q.HoldList(ctx, sqlc.HoldListParams{ID: id, UserID: userID})
	if store.IsNotFound(err) {
		return uuid.Nil, false, nil
	}
	return id, err == nil, err
}

// apply validates the sent fields and writes them onto row, which holds the
// item's current state or the defaults of a new one. list and listValid are
// what holdList returned.
func (in itemInput) apply(now time.Time, row *sqlc.Item, list uuid.UUID, listValid bool) error {
	fields := map[string]string{}

	if in.Title.Set {
		row.Title = strings.TrimSpace(in.Title.Val)
	}
	if n := utf8.RuneCountInString(row.Title); n < 1 || n > maxTitleLen {
		fields["title"] = "Must be 1 to 500 characters."
	}

	if in.Note.Set {
		row.Note = in.Note.Val
		if utf8.RuneCountInString(row.Note) > maxNoteLen {
			fields["note"] = "Must be at most 10000 characters."
		}
	}

	switch {
	case !listValid:
		fields["list_id"] = "Must be one of your lists."
	case list != uuid.Nil:
		row.ListID = list
	}

	if in.Priority.Set {
		row.Priority = in.Priority.Val
		if !reminder.ValidPriority(row.Priority) {
			fields["priority"] = `Must be "low", "normal" or "high".`
		}
	}

	in.applyDue(row, fields)

	if in.Status.Set {
		switch in.Status.Val {
		case "done":
			if row.Status != "done" {
				row.CompletedAt = &now
			}
			row.Status = "done"
		case "open":
			row.Status = "open"
			row.CompletedAt = nil
		default:
			fields["status"] = `Must be "open" or "done".`
		}
	}

	if in.ReminderOverride.Set {
		raw, msg := normalizeOverride(in.ReminderOverride)
		if msg != "" {
			fields["reminder_override"] = msg
		}
		row.ReminderOverride = raw
	}

	if len(in.Subitems) > MaxSubitems {
		fields["subitems"] = "An item can have at most 50 subitems."
	}
	for i, title := range in.Subitems {
		clean, ok := CleanSubitemTitle(title)
		if !ok {
			fields["subitems"] = "Every subitem title must be 1 to 200 characters."
		}
		in.Subitems[i] = clean
	}

	if len(fields) > 0 {
		return api.Validation(fields)
	}
	return nil
}

// Reminders fall up to a week after a deadline and time zones move it by a day,
// and nothing past year 9999 can be written as JSON; so deadlines end well before.
var (
	earliest = time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)
	latest   = time.Date(9000, 12, 31, 23, 59, 59, 0, time.UTC)
)

func inRange(t time.Time) bool {
	return !t.Before(earliest) && !t.After(latest)
}

const rangeMessage = "Must lie between 1970 and 9000."

func (in itemInput) applyDue(row *sqlc.Item, fields map[string]string) {
	switch {
	case in.DueAt.HasValue() && in.DueDate.HasValue():
		fields["due_at"] = "Send either due_at or due_date, not both."
	case in.DueAt.HasValue():
		at, err := time.Parse(time.RFC3339, in.DueAt.Val)
		if err != nil {
			fields["due_at"] = "Must be an RFC 3339 timestamp."
			return
		}
		if !inRange(at) {
			fields["due_at"] = rangeMessage
			return
		}
		row.DueAt, row.DueDate = &at, pgtype.Date{}
	case in.DueDate.HasValue():
		date, err := time.Parse(dateLayout, in.DueDate.Val)
		if err != nil {
			fields["due_date"] = "Must be a date in YYYY-MM-DD format."
			return
		}
		if !inRange(date) {
			fields["due_date"] = rangeMessage
			return
		}
		row.DueAt, row.DueDate = nil, pgtype.Date{Time: date, Valid: true}
	case in.DueAt.Set || in.DueDate.Set:
		row.DueAt, row.DueDate = nil, pgtype.Date{}
	}
}

func normalizeOverride(in api.Opt[Override]) (raw []byte, msg string) {
	if in.Null {
		return nil, ""
	}
	override := Override{Mode: in.Val.Mode}
	switch in.Val.Mode {
	case "off":
	case "custom":
		if in.Val.Before == nil {
			return nil, `"custom" needs a "before" list.`
		}
		before, err := reminder.NormalizeBefore(*in.Val.Before)
		if err != nil {
			return nil, err.Error()
		}
		formatted := reminder.FormatBefore(before)
		override.Before = &formatted
	default:
		return nil, `"mode" must be "off" or "custom".`
	}
	raw, _ = json.Marshal(override)
	return raw, ""
}
