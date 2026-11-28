# 0005 — IDs and link resolution

Status: accepted, 2026-11-28 (moved out of code comments)

## Decision
- A note ID is its root-relative path without `.md`. Reads and writes share the same validation, and writes refuse an ID that accidentally includes the extension. `kb.CanonicalID` is the spelling used for comparisons and public IDs; on filesystems that are sensitive to Unicode normalisation, the on-disk spelling is kept for file access.
- A wikilink resolves to: the exact ID, then a unique basename (only when the target has no `/`), then a unique case-insensitive alias. More than one match is "ambiguous" (the resolver stores an empty ID); no match is "missing". The broken-link report uses those reasons.
- Alias folding keeps `strings.EqualFold` semantics, Unicode fold cycles included.
- Links are found outside code fences and outside matched inline code spans. An opener's info string may not contain backticks. A `LinkRef` keeps the spelling inside the brackets and a 1-based line number counted from the start of the body.
- On a move, `RewriteLinks` keeps each link pointing at the same note and keeps its suffix (heading, alias, embed). `UnifiedDiff` builds a valid whole-file hunk without calling outside tools.
- Frontmatter is optional. Metadata applies only if the whole block decodes; the body is kept byte for byte. Writes serialize safe YAML frontmatter without interpreting the body. Capture shares its timestamp, filename and frontmatter rules across the CLI and MCP.
- File reads and index reads return the same not-found error and exit code.
