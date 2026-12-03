-- name: GetSettings :one
SELECT name, registration, privacy_url FROM instance_settings;

-- name: UpdateSettings :one
UPDATE instance_settings SET name = @name, registration = @registration, privacy_url = @privacy_url
RETURNING name, registration, privacy_url;

-- name: GetSettingsForUpdate :one
SELECT name, registration, privacy_url FROM instance_settings FOR UPDATE;
