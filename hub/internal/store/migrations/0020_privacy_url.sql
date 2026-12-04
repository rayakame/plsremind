-- +goose Up
ALTER TABLE instance_settings ADD COLUMN privacy_url text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE instance_settings DROP COLUMN privacy_url;
