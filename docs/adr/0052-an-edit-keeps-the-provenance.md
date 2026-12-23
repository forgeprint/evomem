# ADR-0052: an edit over HTTP keeps the provenance the store holds

**Status:** accepted · **Date:** 2026-12-22 · **Amends:** ADR-0019 §2

## Context

`PUT /notes/{id}` replaces a note's metadata whole (ADR-0019). The `tainted`
mark lives in the metadata (ADR-0009), so a body that left it out cleared the
warning a model depends on, with nobody having read the note. ADR-0021 says a
person clears it, one note at a time, with `evomem endorse`.

The phone sends the whole metadata back, so it was not losing the mark. It
could undo the opposite: a copy made before the note was endorsed, edited
later, put `tainted` back and dropped `endorsed_at`.

## Decision

The server keeps `tainted`, `origin`, `was_tainted` and `endorsed_at` as the
store has them, whatever the body says, on every `PUT`. Everything else in the
metadata is replaced as before. The user chose this on 2026-12-22.

A body that names one of the four is not refused: the phone sends them on
every edit, and the answer it needs is that its edit was stored.

## Costs

- **A client cannot mark a note tainted by editing it**, and is not told that
  the attempt was ignored.
- **An endorsed note stays endorsed when its text is edited here.** The edit
  comes under the user's own token, which is the same standing (ADR-0019 §3).
- **`transcribed` is not protected.** ADR-0021 says it stays after a reading,
  and a `PUT` that leaves it out still drops it. The phone sends it back.
- **`POST /ingest` still takes these keys from the sender**, on a note that
  has no provenance yet.
