---
name: delete-comment
description: "Audit the code comments in mdkb and clear them: delete tautologies and stale notes, turn excuses into GitHub issues, move real decisions into docs/adr, then lower the comment-lint baseline. Use for '/delete-comment', 'clear the comment baseline', 'commentlint is failing', or when a PR adds comments."
---

# delete-comment

mdkb bans code comments (docs/adr/0001-no-code-comments.md). `scripts/commentlint` counts comments in every `.go` and `.sh` file and checks the counts against `scripts/comment-baseline.txt`. Directives (`//go:`, `//nolint`, `//lint:`, `//line`, `//export`, generated headers, shebangs, `# shellcheck`) don't count.

Optional argument: a path or package to limit the pass to. With no argument, take the whole baseline plus any file that commentlint reports.

## 1. Inventory

```bash
go run ./scripts/commentlint            # lists files above or below the baseline
cat scripts/comment-baseline.txt        # files still allowed comments
grep -rnE '^\s*//|\s//\s' --include=*.go <path>; grep -nE '(^|\s)#' <file>.sh
```

Read about 10 lines around each comment. Do not classify a comment from its text alone.

## 2. Classify each comment

| Kind | Test | Action |
|------|------|--------|
| Tautology | The name, signature or next lines already say it | Delete |
| Stale | It names code or behaviour that has changed, or it was copied from a neighbour | Delete |
| Excuse | It explains why a shortcut, discarded error, source grep, ad hoc migration or similar hack is fine | Delete it and file an issue (step 3) |
| Decision record | It states a non-obvious constraint or trade-off (ordering, concurrency, security, compatibility, a number someone picked) that the code and tests cannot show | Move it into an ADR (step 4), then delete it |

When torn between tautology and decision, ask whether someone could safely change this code without knowing the comment. If not, it is a decision.

## 3. Excuses become issues

One issue per hack: `gh issue create --label enhancement`. In the body, quote the deleted comment with its `file:line`, explain why it is a hack, give the fix, and add a "Done when" that ends in `bash scripts/accept.sh` passing. In T3, link each issue with `link_issue`. If the hack is in an ADR, mention the issue number there.

## 4. Decisions go to ADRs

- Add to the ADR in `docs/adr/` whose theme fits (see its README table). Write a new numbered ADR only for a theme none of them covers, and add its row to `docs/adr/README.md`.
- Write each one as a decision ("X happens before Y, so Z cannot happen"), not as a description of the code.
- Note the date as "(moved out of code comments)" on the Status line.

## 5. Delete and ratchet

- Delete each comment's whole line, or a trailing comment together with the whitespace before it. Then `gofmt -w` the touched files.
- `go run ./scripts/commentlint -update` lowers the baseline. It refuses to raise a count; never use `-seed` to make room for new comments.
- If a test or golden reads comment text (docs_contract_test, formula_test), fix that test rather than keeping the comment. Leave `packaging/homebrew/mdkb.rb` alone: `brew style` requires its comments and the `# <platform>` markers are data (ADR 0008).

## 6. Gate and ship

```bash
bash scripts/accept.sh      # includes commentlint
git diff --shortstat main...HEAD
```

Commit as `chore: delete code comments (<scope>)` and open a PR. The body should hold the classification counts, the issues filed, the ADRs touched, and the lines removed.
