# 0008 — Scripts run on Bash 3.2 and validate before replacing

Status: accepted, 2026-11-28 (moved out of code comments)

## Decision
- `scripts/accept.sh` is the one acceptance check for mdkb (docs/PLAN.md §8). Workers, reviewers and CI all run this exact script, and it takes about a minute.
- Every script must run on stock macOS Bash 3.2: no associative arrays, `mapfile` or `${var,,}`.
- `packaging/homebrew/update-formula.sh` validates every checksum first and only then replaces the formula, leaving the old file intact on any failure. Each `sha256` line carries a `# <platform>` marker comment that ties the hash to its asset; a missing or duplicate asset is rejected.
- `packaging/homebrew/mdkb.rb` keeps `# frozen_string_literal: true` and a one-line class comment, because `brew style` (RuboCop) requires both; `docs_contract_test` pins them. The comment lint does not scan Ruby.
