# ADR-0045: Recall without a model, and long notes read in pieces

**Status:** accepted; measured · **Date:** 2026-12-11 · **Amends:** ADR-0043 §5 (an empty answer), ADR-0008 (`get_note` in full)

## Context

Phase 13 started from a look at `mksglu/context-mode`, a coding-agent plugin
that keeps large tool output out of the context window: it stores the output
in a local SQLite full-text index and gives the agent excerpts. Its licence is
the Elastic License 2.0. Evomem is Apache-2.0, so nothing is taken from it but
ideas: no code, no thresholds, no text.

Three of its ideas touch evomem:

- a second full-text table with a trigram tokenizer, fused with the word
  table by rank;
- a spelling correction, tried only when a search finds nothing;
- an "any of the words" match.

Evomem also has a gap of its own. `get_note` returns a note whole
(`core/mcp/tools.go:446`). Markdown import (ADR-0044) accepts files up to
4 MiB, so a note can be far larger than a client will take in one result.
Claude Code caps an MCP result at 25,000 tokens by default and saves text
over 50,000 characters to a file (code.claude.com/docs/en/mcp, read
2026-12-11). What a real client does with a long note has not been tried.

None of this lifts ADR-0003's limit. There is still no stemming, and
`kilitlenmek` does not find `kilitlendi`. When a model is configured, the
model closes most of that gap (ADR-0043 §7: recall@5 0.087 → 0.696). These
ideas are for a store with no model, and for searches by part of a word, an
identifier or a path. The ADR-0043 fixture has no queries of those kinds, so
it cannot show whether they help.

## Decision

The user chose each of these on 2026-12-11.

### 1. An empty answer stays meaningful

When no note holds every word, search runs a second pass. A query of three
to eight distinct words accepts a note that holds **all but one** of them;
its hits are marked `partial`.

This is narrower than "any of them", the form first chosen. Measured on §6's
fixture with full text, "any of them" lifted ADR-0043's set from 0.087 to
0.217. It also answered the four absent topics that share a word with **6
notes**, so by the rule below it could not ship. "All but one" needs at
least two words in common, and a two-word query does not fall back at all.
§7 has its rows. Above eight words the expression grows (one group per word
left out), and a query that long is a sentence the model searches better.

- **The answer says it is a fallback.** An agent must be able to tell "these
  notes hold most of your words" from "these notes match". A match by
  every word is never mixed with partial ones. When there is none, a note
  that holds every word, some only inside longer ones (§3), comes first,
  unmarked; the partial ones follow, marked.
- **No item adds a hit to a query about a topic no note covers.** The
  fixture gains absent-topic queries that share one ordinary word with a
  note; without them the second pass would meet this vacuously. The bar is
  §6's baseline: full text stays at zero for every absent query, and the
  hybrid returns no more notes than it did before. An item that adds one does
  not ship. (Amended 2026-12-11, after §6 showed the hybrid already fails
  "zero" on its own; the user chose this wording.)

**Spelling correction is out of this phase.** SQLite can read a vocabulary
from `fts5vocab`, but PostgreSQL has no equivalent, and ADR-0028 requires
both backends to behave alike. It would also be the likeliest way to answer a
search about nothing.

### 2. `get_note` returns at most 20,000 characters at a time

- **A note up to 20,000 characters is returned whole, as today.**
- **A longer note** returns its first 20,000 characters, its total length,
  and the offset to ask for next.
- **`get_note` takes `offset` and `length`**, counted in characters (runes),
  not bytes. It does not take a heading: a note is not always Markdown.

20,000 sits well under both of Claude Code's limits above. Characters are
counted, not tokens, because no tokenizer is available here (ADR-0002).
`search_notes` and `get_project_context` keep their 2,000-character cut.

### 3. Trigram matching for part of a word, on both backends

- **SQLite:** a second FTS5 table with `tokenize='trigram'`, without
  `remove_diacritics`.
- **PostgreSQL:** `pg_trgm` with a `gin_trgm_ops` index over the raw content.

Both match regardless of letter case and treat Turkish letters as letters of
their own. A note must hold every part. A query with a part under three
characters gets nothing from this index: leaving the part out would answer
"every part" with "some parts", which §1 refused. Measured: leaving it out
answered `kahve mi` and `go webhook`, absent topics, with 3 notes.

**As built (2026-12-11), three things differ from the paragraph above:**

- **İ is folded to i, on SQLite only, by the triggers.** PostgreSQL's
  `ILIKE` (17, `en_US.utf8`, libc) lowers `İ` to `i`, and SQLite's trigram
  tokenizer does not. Without the fold, `ipta` found `İptal` on one backend
  and not the other. `ı` and `I` stay apart on both: `IĞDIR` finds nothing
  in `ığdır` on either. The query folds `İ` too, and keeps `ı`, which the
  word index folds.
- **Not a third list in the fusion.** The substring matches are appended to
  the word matches, newest first, as one lexical list; when the word index
  found only partial matches (§1), the substring matches go first and are
  not partial. Two lists in the fusion, as ADR-0043 measured, rather than
  lexical evidence counted twice against meaning.
- **PostgreSQL matches with `ILIKE '%part%'`, one per part.** The
  `gin_trgm_ops` index serves it (`EXPLAIN` on 17: a bitmap index scan with
  both conditions). Neither backend's snippet function knows where a trigram
  match starts, so the snippet is cut in Go.

Folding was not chosen because of PostgreSQL. `unaccent` is STABLE, and
PostgreSQL refuses a STABLE function in an index expression
(`schema_postgres.go:160`). The word index gets around that through a text
search configuration, but `pg_trgm` has no such hook. The alternative was a
wrapper that declares `unaccent` IMMUTABLE. That is a false claim: if the
rules ever changed, the index would go stale silently.

Trigrams are for identifiers and paths, which are mostly ASCII. Typing
`veritabani` for `veritabanı` is already handled by the word index, which
folds `ı` (ADR-0003).

`pg_trgm` is a trusted extension: a user with CREATE on the database can
install it (postgresql.org/docs/current/pgtrgm.html, read 2026-12-11). A
store whose role cannot create it still opens, with this search off and the
reason logged on every search; the word index and the model are unaffected.
Not as with `unaccent`, whose failure stops the store opening: a schema-7
store whose `unaccent` somebody else installed opened before this and has
to open after it. Checked on 17: `CREATE EXTENSION IF NOT EXISTS` skips an
installed extension without asking for the privilege, and refuses a new one
to a role without CREATE on the database.

### 4. The phone is not part of this

The phone searches with `content LIKE '%…%'` (`notes_dao.dart:331`). That is
already a substring search, so it does part of what the trigram index adds.
Its search belongs to Phases 10–11.

### 5. Measured before it ships

The fixture in `core/recall/testdata/recall.json` gains these query kinds:

- typos;
- parts of a word;
- identifiers and paths;
- multi-word queries with a word that no note contains;
- both kinds of absent topic described in §1.

The baseline is taken before any code changes. Each item then adds a
before-and-after row to this record. An item that does not gain is not
merged.

### 6. The baseline, before any code changed

Measured on 2026-12-11 with `scripts/measure-recall.sh`. The setup was
`snowflake-arctic-embed2:568m` on Ollama, run in a temporary container bound
to loopback, with floor 0.25. The fixture now has 28 notes: ADR-0043's 25,
plus three that carry paths and identifiers. It has 51 queries, and the top
5 hits are counted. The full-text rows come out the same with no model
(`EVOMEM_MEASURE_WORDS=1`).

| kind | n | full text | hybrid |
| - | - | - | - |
| ADR-0043's set | 23 | recall 0.087 | recall 0.696 |
| ADR-0043's absent topics | 4 | 0 hits | 0 hits |
| part of a word (`kilitlen`, `veritaban`, `yedekle`) | 3 | 0.000 | 0.667 |
| identifier (`secret_tok`, `TELEGRAM_SECRET`, …) | 5 | 0.600 | 1.000 |
| path (`Library/Launch`, `evomem.plist`, …) | 4 | 0.750 | 1.000 |
| typo (`webhok secret`, `kahev makinesi`) | 2 | 0.000 | 1.000 |
| a word in no note (`… secret mismatch`) | 3 | 0.000 | 1.000 |
| absent topic sharing a word (`kahve falı`, …) | 4 | 0 hits | **5 hits** |
| absent topic sharing a substring (`kapı kilit tamiri`, …) | 3 | 0 hits | **3 hits** |

What this says:

- **Adding three notes did not move ADR-0043's numbers.**
- **Full text already finds most identifiers and paths.** `unicode61` splits
  on `_`, `/` and `.`, so `TELEGRAM_SECRET` and `database/schema.go` are
  words it knows. It misses only part of a word: `secret_tok`,
  `arctic-embed` (the note says `embed2`), and `Library/Launch`.
- **With the model, phase 13's kinds are already found**, except
  `kilitlen`. Items 2 and 4 matter for a store with no model.
- **The model answers absent topics that share a word.** It returns 8 hits
  for 6 of the 7 new absent queries, at similarities from 0.255 to 0.406.
  ADR-0043 §5 said the floor "makes an empty answer likelier. It does not
  promise one". This is that limit, measured. It was there before any of
  phase 13's code, and it is not this record's to fix: it is the floor's,
  and a higher floor costs recall (ADR-0043 §7: 0.696 at 0.25, 0.500 at
  0.30). It is listed as its own item in `docs/plan.md`.
- **Not added:** absent topics that are one or two letters from a real
  word. They were for the spelling correction, which §1 took out.

### 7. Measured, item by item

Same fixture and setup as §6. Only rows that moved are shown; every other
row is as in §6.

| item | row | full text before → after | hybrid before → after |
| - | - | - | - |
| 2, "any of the words" (not shipped) | ADR-0043's set | 0.087 → 0.217 | — |
| | identifier / path / typo / extra word | 0.600 / 0.750 / 0 / 0 → 1.000 each | — |
| | absent, sharing a word | 0 → **6 hits** | — |
| 2, "all but one" (shipped) | a word in no note | 0.000 → 1.000 | 1.000 → 1.000 |
| | absent, both kinds | 0 → 0 | 8 → 8 hits |
| 4, part of a word (shipped, after 2) | ADR-0043's set | 0.087 → 0.152 (MRR 0.174) | 0.696 → 0.739 |
| | part of a word | 0 → 1.000 | 0.667 → 1.000 |
| | identifier / path | 0.600 / 0.750 → 1.000 | 1.000 → 1.000 |
| | absent, both kinds | 0 → 0 | 8 → 8 hits |

The "any of the words" row was measured with full text only, on a
throwaway change, and kept for the record.

After item 4, three absent queries joined the fixture (54 queries): a short
word beside one a note holds, `kahve mi`, `AI deploy`, `go webhook`. With
short parts left out of the substring query they took 3 hits on full text;
§3 now refuses such a query, and they take 0. On the hybrid they take 3
both at `cc7f748`, before any of phase 13's code, and now, from the model
alone. Absent topics overall: full text 0 → 0, hybrid 11 → 11.

## Consequences

### Costs accepted

- **Schema 8.** The trigram table needs triggers, and a fill with
  `delete-all`, as `notes_fts` has. On PostgreSQL it needs a second GIN
  index. On SQLite it **doubles the file**: 5,000 synthetic notes of about
  650 bytes went from 5.8 MB to 12.3 MB after `VACUUM`. The vocabulary was
  small; real notes have more distinct trigrams.
- **A substring match has no relevance order.** Neither `ILIKE` nor a
  trigram `MATCH` ranks alike on the two backends, so those matches come
  newest first, after the word matches.
- **Trigram cannot find a term shorter than 3 characters.** "Substrings
  consisting of fewer than 3 unicode characters do not match any rows when
  used with a full-text query" (sqlite.org/fts5.html, read 2026-12-11).
  PostgreSQL falls back to a full index scan for such a pattern.
- **Trigram finds `veritaban` inside `veritabanı`, but not `veritabani`.**
- **A fallback answer is noisier than a strict one.** It is labelled, and it
  has to pass the absent-topic queries before it ships.
- **`get_note` changes for notes over 20,000 characters.** A client that read
  the whole note in one call now reads the first piece and is told how to ask
  for the rest. Shorter notes are unchanged.
- **Long notes are still embedded by their first 8,000 characters only**
  (`core/embed/index.go:17`). Counted on 2026-12-11: none. The server's
  store holds 11 notes, the longest 71 characters. Chunked embedding would
  be its own decision, when a store needs it.

### Not tried

- How `ILIKE` treats Turkish letters under another locale or an ICU
  collation. Measured only on `en_US.utf8` with libc, where it lowers `İ`
  to `i` and leaves `I`/`ı` apart. (The bundled SQLite has the trigram
  tokenizer: tested.)
- What Claude Code and claude.ai do with a 100,000-character `get_note`
  result today.
