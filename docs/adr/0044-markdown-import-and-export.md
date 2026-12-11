# ADR-0044: Notes go out and come back in as Markdown files

**Status:** accepted · **Date:** 2026-12-06

## Context

Phase 9 is about sources. The first one chosen, on 2026-12-06, is a folder of
Markdown files: an Obsidian vault, a directory of notes, or evomem's own
export. It needs no account and no network, and it is tested entirely
offline. Export is also the answer to "can I get my notes out", which until
now meant reading a SQLite file.

The user decided four questions:

- re-importing does not copy;
- a foreign file's front matter is kept but not searched;
- export writes one file per note;
- imported notes are `source_type: markdown` and are not tainted.

Two more were decided after a review of the first version: a file whose
note was deleted here is skipped, and `-tainted` trusts no `evomem_` line
(§2).

### What a Markdown file's header is

CommonMark has no header. Obsidian, which most such folders come from,
calls it properties. The following is from `obsidian.md/help/properties`,
read on 2026-12-06; the page shows no date of its own.

- Properties are YAML between two `---` lines at the top of the file.
- Nested properties are not supported, and are shown only in source mode.
- Each name has one type across a vault. `tags`, `aliases` and `cssclasses`
  are its own.

Nothing in this repository parses YAML, and a parser is a new dependency
(ADR-0002). This record avoids needing one.

## Decision

### 1. One file per note, with the note in `evomem_` properties

`evomem export <dir>` writes `<dir>/<project>/<YYYY-MM-DD>-<id>.md`, dated by
`created_at` in UTC:

```markdown
---
evomem_id: "01JZ…"
evomem_project: "evomem"
evomem_source_type: "telegram"
evomem_created_at: "2026-12-06T10:00:00Z"
evomem_updated_at: "2026-12-06T10:05:00Z"
evomem_metadata: "{\"tainted\":true,\"origin\":\"telegram\"}"
evomem_hash: "9f2c…"
tags:
  - kept from the file this note was imported from
---
The note's content.
```

- **The prefix** keeps evomem's names out of the vault's own: a vault's
  `id` or `project` is left alone.
- **Every value is a JSON string.** A JSON string is a valid YAML
  double-quoted scalar, so Obsidian reads each one as text, and evomem reads
  it back with `encoding/json`. Metadata is a string of JSON rather than a
  nested map, because Obsidian does not display nested properties.
- **`evomem_hash`** is a SHA-256 over what the file decodes to:
  - the trimmed content,
  - the kept header,
  - the metadata as compact JSON.

  Import compares it with the file to tell an edited file from one that was
  only copied (§2). Because it is computed on the decoded values,
  re-quoting a value or switching to CRLF does not count as an edit.
- **Only these seven lines are parsed.** Only a line that starts at column 0
  with `evomem_` and a known name is parsed. Every other line in the block is
  kept as raw text, byte for byte.
- **Other quoting is read too.** An editor that rewrites the header as YAML
  may turn a value single-quoted or plain. Both are read, though this has
  not been tried against Obsidian itself. A value that spans lines, such as
  metadata rewritten as a nested map, makes the file not a note.
- **Kept text cannot pass for evomem's lines.** Export writes a kept line
  that would read as one of evomem's seven, or as `---`, as a YAML comment
  (`# …`). The text is still there, but it cannot rename a note or end the
  header early.
- **Timestamps and permissions.** The file's modification time is set to the
  note's `updated_at`. Files are `0600` and folders `0700`, because a note is
  as private as the store.
- **What export does not do.** It never deletes. Running it again over the
  same folder rewrites the same files.
- **Folder names.** A project's folder name keeps letters, digits, `-`, `_`
  and `.`, and percent-encodes the rest. A leading `.` is encoded too, so no
  project can name `..` or a hidden folder.

### 2. Import matches what it can and copies nothing

`evomem import [-project <id>] [-tainted] <dir>` reads every `.md` and
`.markdown` file under `<dir>`.

- **What it skips.** Files and folders whose names start with `.` are
  skipped, such as `.obsidian`, `.git` and macOS's `._` files. So are
  symbolic links inside the folder, so an import reads nothing outside it.
- **A linked folder.** `<dir>` itself may be a link; it is resolved first.
- **Only UTF-8 text.** A file that is not valid UTF-8, or that contains a
  NUL byte, is reported and skipped. A Windows-1254 note is one example.

**Whatever import writes is dated now.** Sync pushes notes by `updated_at`
past its watermark (ADR-0015). Archiving removes notes whose `created_at`
is before its cutoff, and only those already pushed: their `updated_at` is
at or before the watermark. A note written with last year's `updated_at`
would sit behind the watermark. It would never reach the mirror, and the
next archive run would take it for synced and delete it. The file's own time
is kept where it means something: a foreign note's `created_at`, and the
comparison below.

**A file with `evomem_id` is evomem's own,** and it is matched by that id:

- **Deleted here.** If the note is not here, and this machine deleted it and
  still holds its tombstone, the file is skipped and the skip is reported. A
  note that is here is matched even if a tombstone remains, as it can after
  a restore. The user chose
  this on 2026-12-06, because export deletes nothing, so an old export
  folder would otherwise bring every deleted note back. To bring one back on
  purpose, remove its `evomem_id` line and it is imported as a new note.
- **Not here.** It is added with its own id, project, source type,
  `created_at` and metadata. The `-project` flag does not apply.
- **Here.** The file's version is `evomem_updated_at`.
  - **If the file was edited** (its `evomem_hash` does not match, or it has
    none), the version is the later of that and the file's modification
    time. A file edited in another editor after export is therefore newer
    than the note it came from.
  - **If it is as export wrote it,** the modification time is ignored.
    `cp -r`, a clone or a sync client moves the time of a file nobody
    touched, and that must not overwrite an edit made here since. The note's content and
  metadata are replaced only when that version is later than the note's
  `updated_at` and the file says something different. That is an `Update`,
  so it is dated now. The project and source type are not changed this way.
- **This is a deviation from the plan the user approved,** which said only
  "if newer". The modification time and the dating are what "newer" turned
  out to need.

**A file without one is foreign:**

- Its project is `-project`, or `EVOMEM_PROJECT` when the flag is unset.
- Its source type is `markdown`.
- `created_at` is the file's modification time. `updated_at` is now.
- The metadata holds `markdown_path` (the path under `<dir>`, with `/`) and
  `markdown_front_matter` (the raw header, if there was one).
- It is skipped if a note in that project already has exactly the same
  content after surrounding whitespace is trimmed. This includes a note added
  earlier in the same run.

**A file that cannot be read as either kind is reported and skipped.** The
rest of the import goes on. This covers a file that is empty after its
header, a file over 4 MiB, and a file whose `evomem_` lines do not make a
valid note.

`-tainted` is for a folder somebody else wrote. The user chose its meaning
on 2026-12-06:

- No file's `evomem_` lines are trusted, because they could name a project,
  clear a tainted mark, or overwrite one of your notes by id.
- Every file is foreign. The whole header, `evomem_` lines included, is
  kept as raw text.
- Every note is marked with `origin: markdown`.

Without the flag, an import is the user's own hand, as `evomem add` is
(ADR-0009).

### 3. The header is the file's first thing, or there is none

- **Where it starts.** A header starts only at the first line. A BOM is
  allowed before it, and trailing spaces after the `---` are allowed.
- **Where it ends.** A header ends at the next line that is `---`. Without
  that line there is no header, and the whole file is content.
- **Line endings.** CRLF is read as LF.
- **The content** is what follows the header, trimmed.

## Consequences

### Costs accepted

- **A foreign file edited after it was imported comes in again as a new
  note.** Its content no longer matches, and a foreign file has no id to
  match by. `evomem duplicates` lists both. The way around it is to export
  once and edit the exported copy, which carries an id.
- **Edits on both sides cannot be merged.** If a note is edited here and
  its exported file is edited too, the later one wins, as a pull's does.
  Nothing tells you this happened.
- **For an edited file, its modification time decides.** An edited file
  overwrites an edit made here if the file's time is later. That holds even
  when the file's time moved only because it was copied after being edited.
- **Vault properties are not searched.** Obsidian's `tags` stay raw text in
  metadata. Making them searchable means parsing YAML.
- **Export writes the whole store every time.** It writes one file per
  note, with no record of what was already written. That is fine for one
  person's notes.
- **4 MiB is a chosen limit,** not a measured one.
- **A deletion is remembered only while its tombstone is kept.** An archive
  run clears tombstones that have been synced and are old enough. A deletion
  that arrived by `evomem pull` leaves no tombstone here at all (`Forget`).
  In either case an old export brings the note back as if it were new, and
  the next sync pushes it.
- **Import before pull overwrites the mirror.** A machine that imports an old
  export before `evomem pull` dates those notes now. Its next sync then
  pushes their old content over newer copies on the mirror. Pull first; the
  README says so.
- **A foreign note's `created_at` is the file's time,** as a Jira pull's is
  the issue's. Once a note is synced, an archive run with a cutoff after
  that time removes it from this machine, though not from the mirror. So
  an old vault can leave local search after its first sync and archive.
  The user chose this on 2026-12-08, over dating every imported note the
  day it was imported.
- **Importing never moves a note to another project.** Editing
  `evomem_project` in an exported file and importing it changes nothing
  about where the note is.
- **Nothing here has been tried against a real Obsidian vault.** The
  property format is from Obsidian's documentation. That Obsidian keeps the
  values readable when it rewrites the header is assumed.

### Explicitly not decided here

- One file holding many notes, split by headings.
- Attachments and links between notes (`[[…]]`). Both are kept as text.
- Importing from a phone.
- A panel button for either command.
