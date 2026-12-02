-- name: GetItemByID :one
SELECT * FROM items WHERE id = @id;

-- name: ListOpenItems :many
SELECT * FROM items WHERE user_id = @user_id AND status = 'open' ORDER BY id;

-- name: DeleteItemSchedule :exec
DELETE FROM scheduled_reminders WHERE item_id = @item_id;

-- name: DeleteFutureSchedules :exec
DELETE FROM scheduled_reminders WHERE item_id = ANY(@item_ids::uuid[]) AND fire_at > @now;

-- name: InsertScheduledReminders :copyfrom
INSERT INTO scheduled_reminders (id, item_id, user_id, kind, offset_seconds, manual_id, fire_at, scheduled_for)
VALUES (@id, @item_id, @user_id, @kind, @offset_seconds, @manual_id, @fire_at, @scheduled_for);

-- name: ListHandledReminders :many
SELECT item_id, kind, scheduled_for FROM reminder_log WHERE item_id = ANY(@item_ids::uuid[]);

-- name: ListItemSchedules :many
SELECT * FROM scheduled_reminders WHERE item_id = ANY(@item_ids::uuid[]) FOR UPDATE;

-- name: ListItemScheduleByTime :many
SELECT * FROM scheduled_reminders WHERE item_id = @item_id ORDER BY fire_at, kind, id;
