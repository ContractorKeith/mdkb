# 0002 — Filesystem confinement

Status: accepted, 2026-11-28 (moved out of code comments)

## Context
Agents name notes by ID, and the KB folder can change under mdkb while it runs: files and directories can be swapped for symlinks between a check and a use.

## Decision
- `internal/kb` is the only package that touches KB files.
- Reads and writes open parents through pinned directory handles (`os.Root`). Each parent directory is pinned on the way down and child symlinks are refused, so a directory swapped for a symlink cannot redirect a write.
- The final path component opens with `O_NOFOLLOW`, which closes the last swap window; the pinned handle supplies both data and metadata.
- A read resolves only the requested ID and never walks unrelated notes, so an unreadable neighbour cannot block it.
- `Walk` and `Info` skip the same things (dot-directories, invalid IDs, child symlinks), so counts and listings agree. A missing root is an error; an existing uninitialised root can still be inspected.
- Writes go to a random temp file that is then renamed. Creates use link-without-replace and moves reserve the destination exclusively first, so a note another process creates concurrently is never overwritten.
- `PreviewWrite` and `PreviewInit` run the same checks as the real operation and create nothing. `PlanMove` validates every affected path before any change; `ApplyMove` keeps the original bytes and sends changed link sources through `Write`.
- `Init` leaves an existing KB untouched.

## Consequences
Every new file operation in `internal/kb` must use the pinned root. `TestPackageReadsOnlyThroughPinnedRoot` parses the package and fails on any direct `os.ReadFile`, `os.Open` or `os.OpenFile` (#26).
