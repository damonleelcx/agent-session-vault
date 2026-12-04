-- Unified model from 技术方案 §2.1.
-- Applied once. Later changes are new files, not edits to this one.
-- schema_migrations is created by the migrator before these statements run.

CREATE TABLE source (
    id TEXT PRIMARY KEY,
    tool TEXT NOT NULL,
    install_root TEXT NOT NULL,
    host_app TEXT NOT NULL DEFAULT '',
    account_label TEXT NOT NULL DEFAULT '',
    account_hash TEXT NOT NULL DEFAULT '',
    machine_id TEXT NOT NULL,
    reader TEXT NOT NULL,
    version_fingerprint TEXT NOT NULL DEFAULT '',
    tier TEXT NOT NULL
);

CREATE TABLE session (
    id TEXT PRIMARY KEY,
    source_id TEXT NOT NULL REFERENCES source(id),
    native_id TEXT NOT NULL,
    project_path TEXT NOT NULL DEFAULT '',
    repo_remote TEXT NOT NULL DEFAULT '',
    started_at TEXT,
    ended_at TEXT,
    model TEXT NOT NULL DEFAULT '',
    title TEXT NOT NULL DEFAULT '',
    parse_status TEXT NOT NULL CHECK (parse_status IN ('ok', 'partial', 'failed')),
    source_gone_at TEXT,
    content_hash TEXT NOT NULL DEFAULT '',
    origin TEXT NOT NULL CHECK (origin IN ('collected', 'imported', 'restored')),
    UNIQUE (source_id, native_id)
);

CREATE TABLE message (
    id INTEGER PRIMARY KEY,
    session_id TEXT NOT NULL REFERENCES session(id),
    seq INTEGER NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('user', 'assistant', 'system', 'tool')),
    ts TEXT,
    model TEXT NOT NULL DEFAULT '',
    token_in INTEGER,
    token_out INTEGER,
    UNIQUE (session_id, seq)
);

CREATE TABLE part (
    id INTEGER PRIMARY KEY,
    message_id INTEGER NOT NULL REFERENCES message(id),
    kind TEXT NOT NULL CHECK (kind IN ('text', 'thinking', 'tool_call', 'tool_result', 'image', 'file_ref')),
    tool_name TEXT NOT NULL DEFAULT '',
    text TEXT NOT NULL DEFAULT '',
    json TEXT NOT NULL DEFAULT ''
);

CREATE TABLE raw_segment (
    id INTEGER PRIMARY KEY,
    session_id TEXT NOT NULL REFERENCES session(id),
    blob_hash TEXT NOT NULL,
    kind TEXT NOT NULL CHECK (kind IN ('file', 'jsonl_range', 'sqlite_row')),
    locator TEXT NOT NULL,
    captured_at TEXT NOT NULL
);

CREATE TABLE secret_hit (
    id INTEGER PRIMARY KEY,
    session_id TEXT NOT NULL REFERENCES session(id),
    locator TEXT NOT NULL,
    rule TEXT NOT NULL,
    fingerprint TEXT NOT NULL
);

CREATE TABLE ingest_run (
    id TEXT PRIMARY KEY,
    started_at TEXT NOT NULL,
    ended_at TEXT
);

CREATE TABLE reconcile (
    id INTEGER PRIMARY KEY,
    run_id TEXT NOT NULL REFERENCES ingest_run(id),
    source_id TEXT NOT NULL REFERENCES source(id),
    src_count INTEGER NOT NULL,
    vault_count INTEGER NOT NULL,
    new_count INTEGER NOT NULL,
    failed INTEGER NOT NULL,
    prev_src_count INTEGER,
    status TEXT NOT NULL CHECK (status IN ('RED', 'AMBER', 'GREEN'))
);

CREATE TABLE restore (
    id TEXT PRIMARY KEY,
    session_id TEXT NOT NULL REFERENCES session(id),
    target_source_id TEXT NOT NULL,
    tier TEXT NOT NULL CHECK (tier IN ('R1', 'R2', 'R3')),
    writer TEXT NOT NULL,
    files_json TEXT NOT NULL,
    backup_dir TEXT NOT NULL,
    verify_status TEXT NOT NULL,
    undone_at TEXT
);

CREATE VIRTUAL TABLE fts_message USING fts5(
    text,
    tokenize='trigram'
);
