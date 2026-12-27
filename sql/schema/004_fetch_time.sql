-- +goose Up
ALTER TABLE feeds ADD COLUMN last_fetched_at TIMESTAMPTZ;
CREATE INDEX feeds_fetch_time_idx ON feeds(last_fetched_at NULLS FIRST);
-- +goose Down
DROP INDEX feeds_fetch_time_idx;
ALTER TABLE feeds DROP COLUMN last_fetched_at;
