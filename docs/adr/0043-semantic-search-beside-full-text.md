# ADR-0043: Semantic search beside full text, from a model on this machine

**Status:** accepted · **Date:** 2026-12-06 · **Amends:** ADR-0003, ADR-0027 · **Amended by:** [ADR-0045](0045-recall-without-a-model-and-long-notes.md) (§5: a fallback pass when no note holds every word), [ADR-0046](0046-a-hit-found-by-meaning-alone-is-marked.md) (§5: a hit found by meaning alone is marked)

## Context

Search is full text and nothing else (ADR-0003, ADR-0028 §5). That has three
known gaps, all measured or recorded rather than guessed:

- **No stemming**, on either backend: `kilitlendi` does not find
  `kilitlenmek`. Turkish is agglutinative, so this is felt on almost every
  query.
- **No meaning.** A query has to share a word with the note. "the database
  froze" does not find "veritabanı kilitlendi".
- **Duplicates are not found** anywhere except the proposal queue, which
  only catches identical pending text.

An embedding model fixes the first two and gives the third a measure. The
questions were where the model runs, where the vectors live, when notes are
embedded and what happens to a duplicate. The user answered all four on
2026-12-06.

## Decision

### 1. The interface is OpenAI-compatible embeddings; the default model is local

`POST {EVOMEM_EMBEDDING_URL}/v1/embeddings` with `model` and `input`. The
reply is read from `data[].embedding`, matched to its input by `data[].index`.
This is the same reasoning as ADR-0027 §2 and ADR-0037: "OpenAI-compatible"
names the wire format, not a vendor.

Verified on 2026-12-06 from the sources, not from memory:

- **OpenAI.** `openai/openai-openapi`, `openapi.yaml` `info.version 2.3.0`.
  - `model` and `input` are required, and `input` may be a string or an array.
  - An array holds at most 2048 items, and each input at most 8192 tokens.
  - The response has `data[].{index, embedding}`.
  - The request schema is `additionalProperties: false`, so a field it does
    not know is refused. Only `model` and `input` are sent.
- **Ollama.** `docs.ollama.com/api/openai-compatibility`.
  - It serves `/v1/embeddings` with `model` and `input` as a string or an
    array.
  - A model must be pulled before it is used.
  - A missing model is a `404`. The body is read from Ollama's source, not
    its docs, so only the status is relied on.
- **LM Studio and llama.cpp** list `/v1/embeddings` too. LM Studio does not
  document which fields it accepts, so it is untested here. That is why
  nothing beyond `model` and `input` is sent.

**The default is a compose service**, `embedder`, running the official
`ollama/ollama` image. Its `latest` tag has both linux/arm64 and amd64 builds
(Docker Hub). It listens on 11434 and keeps models under `/root/.ollama`
(`docs.ollama.com/docker`). Like `whisper`, it publishes **no port**, and
nothing outside the compose network reaches it. With
`EVOMEM_EMBEDDING_URL` unset the feature is off: search is the full text it
is today, and no note text goes anywhere.

**The model is `snowflake-arctic-embed2:568m`.**

| | |
| - | - |
| size | 1.2 GB |
| context | 8192 in the model card and in `ollama show`. Measured on Ollama 0.40.21 on 2026-12-06, an input is cut to **2048 tokens** without an error, through both `/v1/embeddings` and `/api/embed`, and with `options.num_ctx` 8192 too. Why is not known. Turkish prose came to about 4.1 characters a token, so 2048 tokens is about 8,400 characters |
| dimensions | 1024, per its model card, and measured on Ollama 0.40.21 on 2026-12-06 |
| licence | Apache-2.0 |
| languages | `tr` is in its model card's language list, which `bge-m3`, `embeddinggemma` and `qwen3-embedding` do not name |

Sources: `ollama.com/library/snowflake-arctic-embed2` and
`huggingface.co/Snowflake/snowflake-arctic-embed-l-v2.0`.

**A query carries the prefix `query: `; a note carries none.** The model card
says so, and its `config_sentence_transformers.json` confirms the exact
string. Ollama's page does not mention it, so evomem adds it. The prefix
belongs to this model, so it is a setting (`EVOMEM_EMBEDDING_QUERY_PREFIX`)
whose default matches the default model. It is not a constant.

**Voyage is not supported.** It is the model Anthropic's documentation
points to, but its request differs: `output_dimension`, `input_type`, and
`encoding_format` without `float`. Supporting it means a second client, as
ADR-0027's amendment needed for Claude, and nobody asked for one.

### 2. Vectors live in a table, and similarity is computed in Go

The new table `note_embeddings` is the same on both backends:

| column | what |
| - | - |
| `note_id` | the note it belongs to |
| `model` | the model that produced it |
| `note_updated_at` | the note's `updated_at` when its content was read to be embedded |
| `dims` | how many numbers it holds |
| `vector` | `BLOB` or `bytea`, little-endian float32 |

It is a new table, not a change to `notes`, so nothing about the atomic
fields moves. Deleting a note deletes its vector in the same transaction.

A query is embedded once. Every vector of the project's notes for the
current model is then read, and cosine similarity is computed in Go.

The alternatives were declined:

- **`sqlite-vec`.** `modernc.org/sqlite` ships a cgo-free build of it from
  v1.47.0 on, as `modernc.org/sqlite/vec`, and this repository's v1.59.0
  has it in the module cache, though not in `vendor/`. It is still pre-v1
  ("expect breaking changes").
- **`pgvector`.** An extension that needs the `pgvector/pgvector` image in
  place of the stock `postgres` one, which ADR-0028 §5 counted as a cost.

Either one would mean two index implementations, one per backend, against
ADR-0028's rule that every query is written for both. The brute-force scan
is one implementation, needs no new dependency (ADR-0002) and keeps both
images stock.

### 3. The model and the note's version are recorded with every vector

A vector is only comparable with vectors from the same model. A vector is
**stale** if its `model` is not the current one, or its `note_updated_at` is
no longer the note's `updated_at`. A stale vector is skipped in search and is
the next thing re-embedded. Changing the model therefore costs one
re-embedding pass and corrupts nothing.

The version is the note's `updated_at`, not a hash of its content. A hash has
to be computed in Go, which means reading every note's content to decide what
is stale. A timestamp is compared in SQL, on both backends, in the same join
that reads the vectors. The cost is that an edit to the metadata alone, such
as endorsing a note, makes its vector stale too, and it is made again. That
costs one request.

Storing checks the version in the same statement: the row is written only if
the note's `updated_at` is still the one that was read. So a note edited while
its vector was being made is not stored as current.

### 4. `evomem serve` embeds in the background, from a bounded queue

This amends ADR-0027's "no timer with nobody present". That rule was about
sending note text to a vendor nobody had approved for that run. Here the
default model is on the same compose network, and the switch is the URL the
operator set.

- A **sweep** finds notes with no vector or a stale one, newest first, and
  embeds them in batches until none is left.
- The worker sweeps when it starts, every minute, and when it is woken. Any
  request to the server that can write and succeeded wakes it. The wake-up
  is a signal, not a queue of ids: the sweep takes whatever is stale when it
  runs, so a pending wake-up covers any number of writes, and a missed one
  costs a minute.
- After a failure the worker waits for the minute, not for the next write,
  so a model that is down is not asked again on every request.
- A refused input (400, 413 or 422) is retried note by note. One note a
  vendor will not take is skipped and does not hold back the rest. Any other
  failure — a 404 for a model not pulled yet, a 429, a 5xx, a refused
  connection — is the model not being there, and the sweep stops.
- `evomem embed` does the same once, from a terminal, for a store `serve` is
  not running against, and reports what it did.

**Embedding never blocks a write.** An ingest returns as soon as the note is
stored, whether or not the model is up. A note that is not embedded yet is
still found by full text.

### 5. Search fuses the two rankings; full text alone when there is no model

`search_notes` and `GET /notes?q=` keep their shape. When embeddings are
configured, each query takes two rankings: full text as today, and
similarity over the project's vectors.

The two are merged by **reciprocal rank fusion**: a note scores
`Σ 1/(60 + rank)` over the lists it appears in (Cormack, Clarke and
Büttcher, SIGIR 2009). Rank fusion is chosen because the two scores, bm25 or
`ts_rank_cd` and cosine, are on scales nobody can add together, while their
ranks are comparable.

A note found only by meaning has no matched words, so its snippet is the
start of its content.

**A note has to be more similar than 0.25 to count as a match by meaning.**
The user chose the number on 2026-12-06 from the measurement in §7. Without a
floor, every query fills every slot: a real model puts every note a little
above zero, and a search about something nobody wrote answered with five
unrelated notes. To an MCP agent, an empty answer is what says "not in
memory", and a floor of zero takes that away. The cost is recall: some notes
a person would want sit below 0.25 too ("login" to the note about the
panel's password, 0.163). The floor belongs to the model, as the prefix does,
so it is a setting, `EVOMEM_EMBEDDING_MIN_SIMILARITY`, and another model
needs its own measurement.

The margin is thin, and the store was small. The closest any absent topic
came was 0.245, over 25 notes. The closest unrelated note rises with the
number of notes, so in a real store some searches about nothing will return a
note or two. The floor makes an empty answer likelier. It does not promise
one.

A `prefix` search, typed as somebody types, is by words alone: half a word
means nothing to a model, and asking one on every keystroke would cost a
request per letter. `evomem search` and `evomem mcp` read the same variables
as `evomem serve`.

When the model is unreachable, search answers with full text and logs why.
**A query never fails because the embedder is down.**

The phone keeps full text. It has no model and works offline (ADR-0028 §2).

### 6. Duplicates are listed, and a person deletes

`evomem duplicates` lists pairs of notes in a project in two groups:

- pairs with identical content, found by hash, which works without a model;
- pairs whose cosine similarity is at or above a threshold, which needs one.

Each pair has its similarity score. Nothing is merged or deleted
automatically. A delete cannot be undone (ADR-0020), and a phone's copy is
not a mistake to remove behind anyone's back.

**The threshold is 0.92.** Measured on 2026-12-06 with the default model:

- No two of the fixture's 25 distinct notes came closer than 0.717.
- The same note reworded in the same language came to 0.952–0.984 (three
  pairs tried by hand).
- The same note translated came to 0.769 (one pair). That is below the threshold and
  inside the range of distinct notes, so a translated duplicate is not found
  by this, and no threshold would find it without also listing distinct
  notes.

0.92 sits between the two groups with room on both sides. It is still four
pairs tried by hand, not a set of real duplicates, so it is a setting (`-threshold`).

### 7. Recall is measured, not assumed

A fixture of Turkish, English and mixed notes is kept under `testdata/`,
with queries and the notes each should find. Every query is written to hit
one of the gaps above: a different word form, a synonym, a translation, or
no shared word at all. `scripts/measure-recall.sh` runs the fixture against
full text and against the hybrid, and reports recall@5 and MRR for each.

It is not part of `ci.sh`, which must run offline (ADR-0028 §3). The
fusion and ranking code is unit-tested there with fixed vectors; only the
real model is left out.

The fixture also has four **queries about nothing in the notes** ("kubernetes
ingress controller", "kedinin aşı takvimi"). Full text answers them with
nothing. Each hit the hybrid returns for one of them is counted as noise.

**Measured on 2026-12-06**: `snowflake-arctic-embed2:568m` on Ollama 0.40.21,
CPU, 25 notes, 23 queries that want a note, top 5.

| | recall@5 | MRR | hits for the 4 absent topics |
| - | - | - | - |
| full text | 0.087 | 0.087 | 0 |
| hybrid, floor 0 | 0.957 | 0.900 | 20 |
| hybrid, floor 0.20 | 0.826 | 0.770 | 7 |
| **hybrid, floor 0.25** | **0.696** | **0.696** | **0** |
| hybrid, floor 0.30 | 0.500 | 0.522 | 0 |
| hybrid, floor 0, no `query: ` prefix | 0.913 | 0.833 | 20 |

Full text finds only the two control queries, as the fixture means it to:
every other query was written to miss it. What the table says is how much
of that gap the model closes, and what each floor costs.

Query to note similarity, with the prefix:

| | min | median | max |
| - | - | - | - |
| to a note the query wants | 0.049 | 0.315 | 0.570 |
| to the closest note it does not want | 0.073 | 0.196 | 0.386 |
| to the closest note, absent topic | 0.154 | 0.234 | 0.245 |

The wanted and unwanted ranges overlap, so no floor separates them cleanly.
0.25 is the lowest floor that answers every absent topic with nothing.
Without the prefix every similarity rises (absent topics reach 0.385) and
recall falls, so the model card's prefix is confirmed, not taken on trust.

One query is missed at every floor: "geri alma" ("roll back" in Turkish) to
an English note about a rollback, at 0.049.

## Consequences

### Costs accepted

- **Another image and another model.** `ollama/ollama` plus about 1.2 GB of
  model in a volume. The model is pulled on first start, so the first
  `docker compose up` needs the network, as `whisper` does (ADR-0037).
- **A background job.** `serve` now does work nobody asked for in that
  moment. It is bounded, and it is off without a URL.
- **The scan is linear.** About 4 KB per note at 1024 dimensions: 10,000
  notes is a 40 MB read per query. That is fine for one person's notes and
  wrong for a shared catalogue. A real index is the record to write then.
- **Pointing the URL at a vendor sends every note's text there**, once, and
  again on every edit. It is the same cost as ADR-0027, without a button
  press each time. `docs/api.md` and `SECURITY.md` say so where the variable
  is described.
- **Results stop being reproducible from the text alone.** Hybrid ranking
  depends on the model's version, so changing the model changes the order.
- **The prefix is model-specific configuration.** Change the model without
  changing the prefix, and quality drops with no error.
- **The floor costs recall.** On the fixture, 0.25 took recall@5 from 0.957
  to 0.696. That was the price of an empty answer for an absent topic, and
  even that is not promised in a larger store (§5).
- **Search results differ between a store with a model and one without.**
  On top of the full-text differences ADR-0028 §5 already named.

### Explicitly not decided here

- **Chunking.** A note is cut to 8,000 characters before it is sent, and
  Ollama then cuts it to 2048 tokens, without an error (§1). For Turkish prose
  the two limits are about the same. Only the start of a long note is searchable by meaning. Notes are
  short. A long imported document would not be.
- **Embeddings on the phone.**
- **Reranking** with a second model.
- **The `ı` fold on SQLite** (ADR-0003's known limit) is Phase 8 work too.
  It changes the full-text index, not this, and is recorded as ADR-0003's
  amendment of the same day.
