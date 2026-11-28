# 0001 — No code comments

Status: accepted, 2026-11-28

## Context
Agents write most of mdkb. An audit of 113 comments found four kinds: tautologies that repeated the code, stale notes about code that had since changed, excuses that let a hack stand (#25, #26, #27), and real decisions, which had no home outside the line they sat on.

## Decision
- Go and shell files carry no comments. Directives are exempt: `//go:` lines, `//nolint`, `//lint:`, `//line`, `//export`, generated-code headers, shebangs and `# shellcheck`.
- A decision a reader could not work out from the code and its tests becomes an ADR in this folder.
- An excuse becomes a GitHub issue to fix the hack, not a comment.
- `scripts/commentlint` (run by `scripts/accept.sh`, so CI runs it too) fails when a file has more comments than `scripts/comment-baseline.txt` allows. It also fails when a file has fewer, so the baseline has to be lowered (`go run ./scripts/commentlint -update`) in the same change. `-update` refuses to raise a count; `-seed` exists only for adopting the lint.
- The `delete-comment` skill repeats the audit.

## Consequences
Names and tests have to carry the explanation. The Homebrew formula is exempt: `brew style` requires its magic comment and class comment, and its `# <platform>` checksum markers are data that `update-formula.sh` reads (ADR 0008). The lint does not scan Ruby.
