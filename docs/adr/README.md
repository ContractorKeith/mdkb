# Architecture decision records

mdkb has no code comments (ADR 0001). A decision someone could not work out from the code and its tests goes here instead.

| ADR | Decision |
|-----|----------|
| [0001](0001-no-code-comments.md) | No code comments; decisions live here, enforced by a ratcheting lint |
| [0002](0002-filesystem-confinement.md) | Every KB file access is confined to pinned directory handles |
| [0003](0003-write-lock-and-publication-order.md) | One cross-process lock covers publish, reindex and commit |
| [0004](0004-rebuildable-index.md) | The SQLite index is a rebuildable cache with stamp-guarded updates |
| [0005](0005-ids-and-link-resolution.md) | Canonical IDs and a fixed link-resolution order |
| [0006](0006-semantic-search.md) | Chunking, embedding batches and hybrid fusion |
| [0007](0007-cli-and-mcp-contract.md) | Root selection, exit codes and the MCP stdout rule |
| [0008](0008-scripts-are-bash-32.md) | Scripts run on stock macOS Bash 3.2 and validate before replacing |

New ADR: copy the shape of an existing one, take the next number, and add a row above.
