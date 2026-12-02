-- name: CreateSession :exec
INSERT INTO sessions (id, user_id, token_hash, created_at, last_used_at, expires_at)
VALUES (@id, @user_id, @token_hash, @now, @now, @expires_at);

-- name: GetSessionUser :one
-- The cap on created_at also holds for a session whose expiry was pushed out before the cap existed.
SELECT s.id AS session_id, s.last_used_at, u.id AS user_id, u.role, u.disabled
FROM sessions s
JOIN users u ON u.id = s.user_id
WHERE s.token_hash = @token_hash AND s.expires_at > @now AND s.created_at > @logged_in_after;

-- name: TouchSession :exec
-- However often it is used, a session ends 90 days after the login that made it.
UPDATE sessions SET last_used_at = @now, expires_at = LEAST(@expires_at::timestamptz, created_at + interval '90 days')
WHERE id = @id;

-- name: DeleteSessionByHash :exec
DELETE FROM sessions WHERE token_hash = @token_hash;

-- name: DeleteUserSessions :exec
DELETE FROM sessions WHERE user_id = @user_id;

-- name: ListLoginMethods :many
SELECT key, type, name, login_enabled, link_enabled FROM login_providers
WHERE login_enabled OR link_enabled
ORDER BY type = 'password' DESC, key;

-- name: GetLoginProvider :one
SELECT * FROM login_providers WHERE key = @key;

-- name: DeleteOtherSessions :exec
DELETE FROM sessions WHERE user_id = @user_id AND id <> @keep_id;

-- name: ProbeTimezone :one
SELECT (now() AT TIME ZONE @name::text)::text;
