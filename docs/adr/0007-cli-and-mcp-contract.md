# 0007 — CLI and MCP contract

Status: accepted, 2026-11-28 (moved out of code comments)

## Decision
- The KB root comes from `--root`, then `MDKB_ROOT`, then user config, then `~/kb`. Once a higher source picks the root, lower ones are not read, so a broken config cannot block an explicit root. Paths expand a leading `~/` and resolve relative to the working directory.
- Exit codes: 0 ok, 2 not found, 3 uninitialised, 4 index or embedding unavailable, 5 write refused. Anything unclassified is a usage or runtime error. `info` returns the same stable shape for an uninitialised folder.
- IDs are validated before any query, so an invalid ID in `mv` or `daily` is a refused write (5), not a not-found (2). `daily` validates the configured directory before treating a missing file as a create.
- The MCP server checks initialisation before registering tools, and stdout belongs to the stdio transport alone.
- Tests run with HOME and config isolated, so a developer's local settings cannot change results.
