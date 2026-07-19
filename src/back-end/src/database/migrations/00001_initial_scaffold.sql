-- +goose Up
-- +goose NO TRANSACTION

-- enable foreign key support
-- cannot do this inside a transaction but that's okay since this is the very first migration
PRAGMA foreign_keys = ON;
PRAGMA busy_timeout = 5000;
PRAGMA synchronous = NORMAL;
PRAGMA temp_store = memory;

CREATE TABLE graphs (
    id INTEGER PRIMARY KEY NOT NULL,
    name TEXT UNIQUE NOT NULL,
    date_created INTEGER NOT NULL,
    date_modified INTEGER NOT NULL,
    organisation TEXT NOT NULL,
    branch TEXT NOT NULL,
    repository TEXT NOT NULL,
    shallow_clone INTEGER NOT NULL,
    clone_submodules INTEGER NOT NULL
) STRICT;

/*
    For nodes and builds we'll go with UUIDv7 initially.
    Nodes, and their id, get generated client side, and need to generate their globally unique ID without waiting for the backend to respond.
    Builds could be an integer, but then if builds are deleted, assuming we don't use AUTOINCREMENT, we'd potentially get reused IDs. That would be confusing to an end user.
    This is probably a bit slower than using ints, but needs benchmarking at scale
*/
CREATE TABLE nodes (
    id TEXT PRIMARY KEY NOT NULL,
    name TEXT,
    command TEXT,
    connections TEXT,
    graph_id INTEGER NOT NULL REFERENCES graphs(id) ON DELETE CASCADE,
    coordinates TEXT NOT NULL,
    organisation TEXT,
    branch TEXT,
    repository TEXT,
    shallow_clone INTEGER,
    clone_submodules INTEGER,
    deleted INTEGER NOT NULL
) STRICT;

CREATE TABLE builds (
    id TEXT PRIMARY KEY NOT NULL,
    node_id TEXT NOT NULL REFERENCES nodes(id) ON DELETE CASCADE,
    commit_info_id INTEGER NOT NULL REFERENCES commits(id) ON DELETE CASCADE,
    pipeline_execution_id TEXT NOT NULL,
    build_status TEXT,
    -- TODO: At some point we could just drop this column as date started can be derived from the first 48 bits of the build id since its UUIDv7
    date_started INTEGER NOT NULL,
    date_completed INTEGER,
    logs TEXT
) STRICT;

CREATE TABLE commits (
    id INTEGER PRIMARY KEY NOT NULL,
    sha TEXT NOT NULL,
    author TEXT NOT NULL,
    message TEXT NOT NULL,
    date_created TEXT NOT NULL
) STRICT;

CREATE TABLE global_settings (
    id INTEGER PRIMARY KEY CHECK (id = 0),
    github_token TEXT UNIQUE NOT NULL,
    use_local_repo INTEGER NOT NULL
) STRICT;

-- +goose Down
DROP TABLE IF EXISTS builds;
DROP TABLE IF EXISTS nodes;
DROP TABLE IF EXISTS graphs;
DROP TABLE IF EXISTS global_settings;
DROP TABLE IF EXISTS commits;
-- undo pragmas
PRAGMA journal_mode = DELETE;
PRAGMA foreign_keys = OFF;
PRAGMA busy_timeout = 0;
PRAGMA synchronous = FULL;
PRAGMA temp_store = DEFAULT;
