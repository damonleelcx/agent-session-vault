-- File cursors for incremental ingest. Not part of the unified session model.

CREATE TABLE ingest_cursor (
    path TEXT PRIMARY KEY,
    size INTEGER NOT NULL,
    prefix_hash TEXT NOT NULL
);
