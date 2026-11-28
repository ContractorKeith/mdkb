# 0004 — The index is a rebuildable cache

Status: accepted, 2026-11-28 (moved out of code comments)

## Context
Files are the source of truth. The SQLite index exists for speed and can be deleted at any time.

## Decision
- `internal/index` is the only package that imports `database/sql`; the MCP server reaches SQL only through it, and a test checks the import graph. `internal/search` owns the public ranked `Hit`; `index.Match` is the storage shape.
- The cache path hashes the physical root, so different paths to the same folder share one cache.
- Open or schema failures count as "unreadable" (exit 4), separate from ordinary query errors. A full reindex throws away an unreadable cache and all its SQLite sidecar files before retrying.
- Sync applies changed files and removes vanished notes in one transaction. A note whose mtime and size are unchanged is never rewritten, and an unchanged sync never touches the link graph.
- When links resolve, every target is rechecked, because adding a note can make an old basename or alias match ambiguous.
- Embeddings for a note are stored only if its indexed stamp still matches, and a failure partway rolls back the delete and every insert.
- Link totals are counted independently of report caps.
- The cache records `schemaVersion` in `PRAGMA user_version`. A cache with any other version is deleted with its sidecars and rebuilt on open, never patched column by column (#25). Changing the schema means bumping `schemaVersion`.
