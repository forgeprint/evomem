# ADR-0003: unicode61 tokenising, and what it does not fold

**Status:** accepted · **Date:** 2026-10-06 · **Amended by:** ADR-0028,
[ADR-0043](0043-semantic-search-beside-full-text.md) (meaning beside words)

## Context

Notes are written in Turkish and English, often mixed, and often from a
keyboard that is not set up for Turkish. FTS5 ships `unicode61`, `ascii` and
`porter`; none is Turkish-aware, and a custom tokeniser is not reachable from
a pure-Go driver without writing one.

## Decision

Tokenise with `unicode61 remove_diacritics 2`.

## Consequences

- A diacritic folds onto its base letter in both the index and the query, so
  `dugum` finds `düğüm` and `cozulemedi` finds `çözülemedi`. Case folds too.
- ~~**`ı` does not fold to `i`.**~~ It does on both backends since the
  amendment of 2026-12-06 below. U+0131 is its own letter in Unicode, not an `i`
  carrying a mark, so nothing decomposes: `veritabani` does not find
  `veritabanı`. A test pins this so it is a known limit rather than a bug
  report — `TestSearchFoldsDotlessIOnlyOnPostgres` since the amendment below,
  which asserts both backends' behaviour.
- There is no stemming, so `kilitlendi` does not find `kilitlenmek`. Turkish is
  agglutinative and this will be felt. Prefix search (`SearchQuery.Prefix`)
  covers the common case of a word the user has not finished typing.
- Fixing either properly means a Turkish-aware tokeniser or a stemmer, which
  would be a new dependency and so needs its own decision.

## Amendment, 2026-10-09 (ADR-0028)

This record described one backend. There are now two, and one of the limits
above is no longer true on both.

**`ı` folds to `i` on PostgreSQL.** The server's store uses a text search
configuration with `unaccent` as a dictionary, and `unaccent('veritabanı')`
is `veritabani` — measured, not assumed. So `veritabani` *does* find
`veritabanı` there, while on SQLite it still does not.

That is the better answer for Turkish and it costs nothing, so it is kept
rather than crippled to match. `TestSearchFoldsDotlessIOnlyOnPostgres` (renamed
`TestSearchFoldsDotlessIOnBothBackends` on 2026-12-06) asserts
both behaviours, one per backend, so neither can drift unnoticed.

Everything else here holds on both: diacritics fold, case folds, and there is
**no stemming** — PostgreSQL has no built-in Turkish dictionary, so its
configuration is `COPY = simple`, which stems nothing, exactly as unicode61
does not. `kilitlendi` still does not find `kilitlenmek` anywhere.

## Amendment, 2026-12-06: `ı` folds on SQLite too

**`ı` folds to `i` on both backends now.** The limit above has been the one
difference in search results between the two stores, and it was the worst one
for Turkish typed on a keyboard without Turkish letters.

**How.** The SQLite index is given the content with `ı` replaced by `i`. The
three triggers do it with `replace(content, 'ı', 'i')`, and so does
rebuilding. The terms of a query are folded the same way. Nothing is added:
no tokeniser, no dependency, no column. `notes.content` is stored as written.

**Why that keeps the snippet right, and the test that says so.** One letter
folded onto another leaves every token where it was. `snippet()` takes the
positions of the matches from the index and finds them in the content as
written. So a search for `veritabani` returns `[veritabanı]`, marked as
written. `TestSearchFoldsDotlessIOnBothBackends` pins that, along with the
fold surviving an edit.

**Two consequences.**

- **`RebuildIndex` no longer uses FTS5's `rebuild`.** `rebuild` reads
  `notes.content` unfolded, so the first repair would have undone the fold.
  It uses `delete-all` and fills the index again with the content folded.
  `TestRebuildingTheIndexKeepsTheFold` pins it.
- **Schema 7 re-indexes an older store.** It drops the old triggers, creates
  the folding ones, and fills the index again. A large store takes a moment
  the first time this build opens it. `TestAnOlderStoreIsReindexedFolded`
  sets up a store as schema 6 left it, opens it, and checks.

Stemming is still not there: `kilitlendi` does not find `kilitlenmek` by its
words. Search by meaning ([ADR-0043](0043-semantic-search-beside-full-text.md))
is what addresses that, where a model is configured.

**The phone's own search is not changed.** Its SQLite is sqflite's, its index
is its own, and it searches by words as before.

