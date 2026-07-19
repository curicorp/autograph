-- +goose Up
-- +goose StatementBegin
CREATE TABLE graph_sequences (
    graph_id INTEGER PRIMARY KEY NOT NULL REFERENCES graphs(id) ON DELETE CASCADE,
    count INTEGER NOT NULL
) STRICT;

CREATE TABLE node_sequences (
    node_id TEXT PRIMARY KEY NOT NULL REFERENCES nodes(id) ON DELETE CASCADE,
    count INTEGER NOT NULL
) STRICT;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS node_sequences;
DROP TABLE IF EXISTS graph_sequences;
-- +goose StatementEnd
