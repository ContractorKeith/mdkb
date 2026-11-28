# 0006 — Semantic search

Status: accepted, 2026-11-28 (moved out of code comments)

## Decision
- Chunks end at a paragraph break near 200 words and carry 40 words into the next chunk. A paragraph over the limit splits at the word limit. An empty note still embeds its title.
- Ollama gets at most 16 inputs per request. A failure never returns partial vectors, and a timeout while reading the body counts as "unavailable", the same as one before headers.
- In automatic mode, mdkb picks hybrid when it can and falls back to keyword only when it chose hybrid itself. A mode the user asked for fails loudly.
- Keyword search uses BM25, where a lower score ranks higher. Hybrid fusion uses 1-based ranks and sorts before rounding, so close scores keep their order.
- The test Ollama double (`embedtest`) gives controlled paraphrases identical dimensions and does no outside I/O. Eval relevance judgments live in `testdata/eval`.
