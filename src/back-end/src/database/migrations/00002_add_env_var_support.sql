-- +goose Up
-- +goose StatementBegin
ALTER TABLE graphs
ADD COLUMN env_vars TEXT;

ALTER TABLE global_settings
ADD COLUMN env_vars TEXT;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE graphs
DROP COLUMN env_vars;

ALTER TABLE global_settings
DROP COLUMN env_vars;
-- +goose StatementEnd
