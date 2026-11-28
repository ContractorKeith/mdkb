# 0003 — Write lock and publication order

Status: accepted, 2026-11-28 (moved out of code comments)

## Context
The CLI and any number of MCP sessions can write to one KB at once, and each write touches the file, the SQLite cache and optionally git.

## Decision
- `kb.LockWrites` is a lock across processes covering file changes and cache transactions. It is released only after reindexing and any git commit.
- The first sync on open also writes SQLite, so it takes the same lock as note publication.
- Inside one MCP server, sync, query and write calls are serialized across sessions.
- Layering: `kb.Write` only publishes the file. `internal/app` owns the order (publish, reindex the single note, commit), so the CLI and MCP share one path. `SyncNote` reindexes one note and rechecks how links resolve.
- Commits happen in the application layer after publication, read the user's commit setting there, and stage only the paths the write touched. A moved source that git never tracked has no deletion to stage.
- A failing commit (a hook, for example) reports `commit:false` and leaves the published note in place. `CommitWriteStatus` reports whether HEAD actually moved.

## Consequences
A write is durable once the file is published, whatever git does afterwards.
