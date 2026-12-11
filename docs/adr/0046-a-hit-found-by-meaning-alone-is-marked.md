# ADR-0046: A hit found by meaning alone is marked, and the floor stays

**Status:** accepted; measured · **Date:** 2026-12-11 · **Amends:** ADR-0043 §5 (what an answer by meaning says)

## Context

ADR-0045 §6 measured a limit that ADR-0043 §5 had only named. With the floor
at 0.25, the hybrid answers absent topics that share a word or part of a word
with a note: `kahve falı` returns the coffee machine note at 0.406. With the
three queries ADR-0045 §7 added, 11 hits come back over 10 such queries.
Full text answers all of them with nothing.

The plan item asked for a decision before any change: try a fix or not, and
if so, which one.

## Measured: no rule on the similarity separates them

Every query's similarity to every note was taken with the default model
(`snowflake-arctic-embed2:568m`, query prefix `query: `), on the fixture of
28 notes and 54 queries. The rules below were scored on the meaning list
alone, top 5, offline. The hybrid adds full text, so its recall is higher;
the comparison between rows holds.

| rule | ADR-0043's set, recall | absent topics, hits |
| - | - | - |
| similarity > 0.25 (today) | 0.696 | 11 |
| similarity > 0.28 | 0.609 | 7 |
| similarity > 0.30 | 0.500 | 6 |
| > 0.25 and z > 2.5 over the query's similarities to every note | 0.587 | 7 |
| > 0.25 and z > 3.0 | 0.370 | 3 |
| > 0.25 and more than 0.10–0.15 above the median | 0.696 | 11 |

The absent topics sit inside the range of the correct hits, not below it.

- `kahve falı` reaches 0.406, with z 3.67.
- `shopping list` finds its note at 0.261, with z 3.41.
- `login` finds its note at 0.163.

The model does see a coffee machine note as near to a coffee fortune. No
cutoff on that number keeps one and drops the other. A rule relative to the
rest of the store would also not carry over: it depends on how many notes
there are and what they are about. The server store holds 11.

## Decision

**The floor stays at 0.25.** ADR-0043 §7 chose it, and nothing measured here
argues for moving it.

**A hit found by meaning alone is marked.** It shares no word or part of a
word with the query, so it is the model's guess at the topic, not a match.
The reader is told, as ADR-0045 §1 tells it about a partial match:

- `SearchHit.meaning_only` is true, and `similarity` carries the cosine. A
  hit found by its words as well carries the similarity too, unmarked. The
  API and the CLI pass the hit on as it is.
- `search_notes` no longer calls such an answer "matching". It says those
  marked "were found by meaning alone: each may not be about it", and puts
  the similarity on each.

An agent reading `kahve falı → ofise kahve makinesi geldi (by meaning alone,
similarity 0.41)` can tell that this is not about coffee fortunes. A
threshold could not.

## Measured

Through the real path, with the model, after the change:

- Every row's recall is unchanged: ADR-0043's set 0.739, as in ADR-0045 §7.
- Absent topics: 11 hits, **all 11 marked**. No note found by its words is
  marked; that holds by construction, since the mark is set only on a note
  the lexical list does not hold.

## Consequences

### Costs accepted

- **The leak is labelled, not removed.** A topic no note covers still comes
  back with up to five notes. A client that ignores the mark sees what it saw
  before.
- **Most correct hits are marked too.** The hybrid's lead over full text
  (0.152 vs 0.739) is mostly notes found by meaning alone. The mark says how
  a note was found, not whether it is right.
- **Two more fields on every search hit**, omitted when empty.

### Not tried

- A reranker that reads the query and the note together. It is a second
  model and a dependency, which is its own decision.
- A floor per query kind, or one learned from use. There is no data from use
  yet.
