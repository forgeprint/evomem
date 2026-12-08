package markdown

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/forgeprint/evomem/shared/database"
	"github.com/forgeprint/evomem/shared/models"
)

func store(t *testing.T) *database.DB {
	t.Helper()
	db, err := database.OpenMemory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func write(t *testing.T, root, name, content string) string {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func all(t *testing.T, db *database.DB) []*models.Note {
	t.Helper()
	notes, err := db.List(context.Background(), database.ListOptions{Limit: 1000})
	if err != nil {
		t.Fatal(err)
	}
	return notes
}

func mustImport(t *testing.T, db *database.DB, root string, opts Options) Result {
	t.Helper()
	r, err := Import(context.Background(), db, root, opts)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestExportThenImportRestoresEveryNote(t *testing.T) {
	ctx := context.Background()
	from := store(t)
	want := []*models.Note{sample(), sample()}
	want[1].ProjectID, want[1].Content, want[1].Metadata = "other", "ikinci not", nil
	for _, n := range want {
		if _, err := from.Absorb(ctx, n); err != nil {
			t.Fatal(err)
		}
	}
	dir := t.TempDir()
	written, err := Export(ctx, from, dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if written != 2 {
		t.Fatalf("wrote %d files", written)
	}

	to := store(t)
	start := time.Now().UTC()
	r := mustImport(t, to, dir, Options{ProjectID: "ignored"})
	if r.Added != 2 || r.Updated+r.Unchanged+r.Duplicates+len(r.Skipped) != 0 {
		t.Fatalf("result %+v", r)
	}
	for _, n := range want {
		got, err := to.Get(ctx, n.ID)
		if err != nil {
			t.Fatal(err)
		}
		// updated_at is the import's own time: the write happened here,
		// and sync pushes by it (ADR-0044 §2).
		if got.ProjectID != n.ProjectID || got.Content != n.Content || got.SourceType != n.SourceType ||
			!got.CreatedAt.Equal(n.CreatedAt) || got.UpdatedAt.Before(start) ||
			!reflect.DeepEqual(got.Metadata, n.Metadata) {
			t.Errorf("restored %+v\nwant     %+v", got, n)
		}
	}
}

func TestExportedFilesArePrivateAndDatedByTheNote(t *testing.T) {
	ctx := context.Background()
	db := store(t)
	n := sample()
	n.ProjectID = "evomem"
	if _, err := db.Absorb(ctx, n); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	keep := write(t, dir, "evomem/mine.txt", "not a note")
	if _, err := Export(ctx, db, dir, "evomem"); err != nil {
		t.Fatal(err)
	}
	if _, err := Export(ctx, db, dir, "evomem"); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, filepath.FromSlash(FileName(n)))
	info, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if !info.ModTime().Equal(n.UpdatedAt.Truncate(time.Microsecond)) && !info.ModTime().Equal(n.UpdatedAt) {
		t.Errorf("modified %v, want the note's updated_at %v", info.ModTime(), n.UpdatedAt)
	}
	if runtime.GOOS != "windows" {
		if info.Mode().Perm() != 0o600 {
			t.Errorf("file mode %v", info.Mode().Perm())
		}
		d, _ := os.Stat(filepath.Dir(p))
		if d.Mode().Perm() != 0o700 {
			t.Errorf("folder mode %v", d.Mode().Perm())
		}
	}
	if _, err := os.Stat(keep); err != nil {
		t.Errorf("export removed a file it did not write: %v", err)
	}
}

func TestExportNarrowsToOneProject(t *testing.T) {
	ctx := context.Background()
	db := store(t)
	for _, p := range []string{"a", "b"} {
		if err := db.Create(ctx, &models.Note{ProjectID: p, Content: "x " + p, SourceType: models.SourceManual}); err != nil {
			t.Fatal(err)
		}
	}
	n, err := Export(ctx, db, t.TempDir(), "a")
	if err != nil || n != 1 {
		t.Fatalf("wrote %d, %v", n, err)
	}
}

func TestImportingTheSameFolderTwiceCopiesNothing(t *testing.T) {
	db := store(t)
	dir := t.TempDir()
	write(t, dir, "one.md", obsidian)
	write(t, dir, "sub/two.markdown", "Market listesi: süt, yumurta.")
	write(t, dir, "sub/copy.md", "  Market listesi: süt, yumurta.\n\n")
	write(t, dir, "notes.txt", "not markdown")

	r := mustImport(t, db, dir, Options{ProjectID: "vault"})
	if r.Added != 2 || r.Duplicates != 1 {
		t.Fatalf("first run %+v", r)
	}
	r = mustImport(t, db, dir, Options{ProjectID: "vault"})
	if r.Added != 0 || r.Duplicates != 3 {
		t.Fatalf("second run %+v", r)
	}
	if got := len(all(t, db)); got != 2 {
		t.Errorf("%d notes after two runs", got)
	}
}

func TestTheSameContentInAnotherProjectIsNotADuplicate(t *testing.T) {
	db := store(t)
	dir := t.TempDir()
	write(t, dir, "a.md", "aynı metin")
	mustImport(t, db, dir, Options{ProjectID: "one"})
	r := mustImport(t, db, dir, Options{ProjectID: "two"})
	if r.Added != 1 {
		t.Errorf("result %+v", r)
	}
}

func TestAForeignNoteCarriesItsPathAndTime(t *testing.T) {
	db := store(t)
	dir := t.TempDir()
	p := write(t, dir, "deep/er/kilit.md", obsidian)
	at := time.Date(2025, 3, 1, 9, 30, 0, 0, time.UTC)
	if err := os.Chtimes(p, at, at); err != nil {
		t.Fatal(err)
	}
	start := time.Now().UTC()
	mustImport(t, db, dir, Options{ProjectID: "vault"})
	n := all(t, db)[0]
	if n.ProjectID != "vault" || n.SourceType != models.SourceMarkdown || !n.CreatedAt.Equal(at) ||
		n.UpdatedAt.Before(start) {
		t.Errorf("note %+v", n)
	}
	if got, _ := n.MetaString(MetaPath); got != "deep/er/kilit.md" {
		t.Errorf("path %q", got)
	}
	if got, _ := n.MetaString(MetaFrontMatter); !strings.HasPrefix(got, "tags:") {
		t.Errorf("front matter %q", got)
	}
	if n.Tainted() {
		t.Error("an import without -tainted marked the note")
	}
}

func TestImportedNotesAreWaitingToBeSynced(t *testing.T) {
	ctx := context.Background()
	from := store(t)
	old := sample()
	old.CreatedAt = time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	old.UpdatedAt = old.CreatedAt
	if _, err := from.Absorb(ctx, old); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if _, err := Export(ctx, from, dir, ""); err != nil {
		t.Fatal(err)
	}
	p := write(t, dir, "foreign.md", "eski bir dosya")
	if err := os.Chtimes(p, old.CreatedAt, old.CreatedAt); err != nil {
		t.Fatal(err)
	}

	db := store(t)
	// Everything up to now has been pushed: what an import writes has
	// to land after this, or it never reaches the mirror and an archive
	// run takes it for synced.
	if err := db.SetCursor(ctx, database.CursorNotes,
		database.Cursor{UpdatedAt: time.Now().UTC().Add(-time.Second), ID: models.NewULID()}); err != nil {
		t.Fatal(err)
	}
	mustImport(t, db, dir, Options{ProjectID: "vault"})
	pending, _, err := db.PendingCount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if pending != 2 {
		t.Errorf("%d notes waiting to be synced, want both imported ones", pending)
	}
}

func TestAFileForANoteDeletedHereIsSkipped(t *testing.T) {
	db, n, p := exported(t)
	if err := db.Delete(context.Background(), n.ID); err != nil {
		t.Fatal(err)
	}
	r := mustImport(t, db, filepath.Dir(filepath.Dir(p)), Options{})
	if r.Added != 0 || len(r.Skipped) != 1 || !strings.Contains(r.Skipped[0].Reason, "deleted") {
		t.Fatalf("result %+v", r)
	}
	if _, err := db.Get(context.Background(), n.ID); err == nil {
		t.Error("a deleted note came back")
	}
}

func TestTaintedTrustsNoEvomemHeader(t *testing.T) {
	db, n, p := exported(t)
	dir := filepath.Dir(filepath.Dir(p))
	write(t, dir, "broken.md", "---\nevomem_id: \"nope\"\n---\nbirinin notu\n")
	data, _ := os.ReadFile(p)
	if err := os.WriteFile(p, []byte(strings.Replace(string(data), "İkinci", "Değiştirilmiş", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	later := n.UpdatedAt.Add(time.Hour)
	if err := os.Chtimes(p, later, later); err != nil {
		t.Fatal(err)
	}

	r := mustImport(t, db, dir, Options{ProjectID: "theirs", Tainted: true})
	if r.Added != 2 || r.Updated != 0 || len(r.Skipped) != 0 {
		t.Fatalf("result %+v", r)
	}
	mine, _ := db.Get(context.Background(), n.ID)
	if strings.Contains(mine.Content, "Değiştirilmiş") {
		t.Error("a tainted import overwrote a note by its id")
	}
	theirs, err := db.List(context.Background(), database.ListOptions{ProjectID: "theirs"})
	if err != nil {
		t.Fatal(err)
	}
	for _, got := range theirs {
		fm, _ := got.MetaString(MetaFrontMatter)
		if got.ID == n.ID || !got.Tainted() || !strings.Contains(fm, "evomem_id") {
			t.Errorf("note %s: tainted %v, front matter %q", got.ID, got.Tainted(), fm)
		}
	}
}

func TestAFolderReachedThroughALinkIsRead(t *testing.T) {
	db := store(t)
	real := t.TempDir()
	write(t, real, "a.md", "bağlantının ardındaki not")
	link := filepath.Join(t.TempDir(), "vault")
	if err := os.Symlink(real, link); err != nil {
		t.Skip("no symlinks here:", err)
	}
	if r := mustImport(t, db, link, Options{ProjectID: "vault"}); r.Added != 1 {
		t.Errorf("result %+v", r)
	}
}

func TestDotFilesAndWhatIsNotTextAreSkipped(t *testing.T) {
	db := store(t)
	dir := t.TempDir()
	write(t, dir, "._note.md", "macOS resource fork")
	write(t, dir, "nul.md", "a\x00b")
	write(t, dir, "latin.md", "Veritaban\xfd kilitlendi")
	write(t, dir, "fine.md", "metin")
	r := mustImport(t, db, dir, Options{ProjectID: "vault"})
	if r.Added != 1 || len(r.Skipped) != 2 {
		t.Fatalf("result %+v", r)
	}
	for _, s := range r.Skipped {
		if !strings.Contains(s.Reason, "UTF-8") {
			t.Errorf("skip %+v", s)
		}
	}
}

func TestTaintedMarksEveryNoteTheRunWrites(t *testing.T) {
	db := store(t)
	dir := t.TempDir()
	write(t, dir, "a.md", "birinin notu")
	mustImport(t, db, dir, Options{ProjectID: "vault", Tainted: true})
	n := all(t, db)[0]
	if !n.Tainted() {
		t.Error("not tainted")
	}
	if got, _ := n.MetaString(models.MetaOrigin); got != "markdown" {
		t.Errorf("origin %q", got)
	}
}

func exported(t *testing.T) (*database.DB, *models.Note, string) {
	t.Helper()
	ctx := context.Background()
	db := store(t)
	n := sample()
	n.ProjectID = "evomem"
	if _, err := db.Absorb(ctx, n); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if _, err := Export(ctx, db, dir, ""); err != nil {
		t.Fatal(err)
	}
	return db, n, filepath.Join(dir, filepath.FromSlash(FileName(n)))
}

func TestAnExportedFileEditedLaterUpdatesTheNote(t *testing.T) {
	db, n, p := exported(t)
	data, _ := os.ReadFile(p)
	edited := strings.Replace(string(data), "İkinci paragraf", "Düzeltilmiş paragraf", 1)
	edited = strings.Replace(edited, "\n---\n", "\ntags: [yeni]\n---\n", 1)
	if err := os.WriteFile(p, []byte(edited), 0o600); err != nil {
		t.Fatal(err)
	}
	at := n.UpdatedAt.Add(time.Hour)
	if err := os.Chtimes(p, at, at); err != nil {
		t.Fatal(err)
	}

	start := time.Now().UTC()
	r := mustImport(t, db, filepath.Dir(filepath.Dir(p)), Options{})
	if r.Updated != 1 {
		t.Fatalf("result %+v", r)
	}
	got, _ := db.Get(context.Background(), n.ID)
	if !strings.Contains(got.Content, "Düzeltilmiş paragraf") || got.UpdatedAt.Before(start) {
		t.Errorf("note %q at %v", got.Content, got.UpdatedAt)
	}
	if fm, _ := got.MetaString(MetaFrontMatter); fm != "tags: [yeni]" {
		t.Errorf("front matter %q", fm)
	}
	if !got.Tainted() {
		t.Error("the edit lost the note's own metadata")
	}
}

func TestANoteEditedHereIsNotOverwrittenByAnOlderFile(t *testing.T) {
	db, n, p := exported(t)
	data, _ := os.ReadFile(p)
	if err := os.WriteFile(p, []byte(strings.Replace(string(data), "İkinci", "Dosyada", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(p, n.UpdatedAt, n.UpdatedAt); err != nil {
		t.Fatal(err)
	}
	here, _ := db.Get(context.Background(), n.ID)
	here.Content = "burada düzeltildi"
	if err := db.Update(context.Background(), here); err != nil {
		t.Fatal(err)
	}

	r := mustImport(t, db, filepath.Dir(filepath.Dir(p)), Options{})
	if r.Unchanged != 1 {
		t.Fatalf("result %+v", r)
	}
	got, _ := db.Get(context.Background(), n.ID)
	if got.Content != "burada düzeltildi" {
		t.Errorf("content %q", got.Content)
	}
}

func TestAnUnchangedFileWithANewerTimeWritesNothing(t *testing.T) {
	db, n, p := exported(t)
	later := time.Now().Add(time.Hour)
	if err := os.Chtimes(p, later, later); err != nil {
		t.Fatal(err)
	}
	r := mustImport(t, db, filepath.Dir(filepath.Dir(p)), Options{})
	if r.Unchanged != 1 {
		t.Fatalf("result %+v", r)
	}
	got, _ := db.Get(context.Background(), n.ID)
	if !got.UpdatedAt.Equal(n.UpdatedAt) {
		t.Errorf("updated_at moved to %v", got.UpdatedAt)
	}
}

func TestACopiedExportDoesNotOverwriteAnEditMadeHere(t *testing.T) {
	db, n, p := exported(t)
	here, _ := db.Get(context.Background(), n.ID)
	here.Content = "burada düzeltildi"
	if err := db.Update(context.Background(), here); err != nil {
		t.Fatal(err)
	}
	// cp -r, a clone or a sync client: the file is untouched, its time
	// is not.
	later := time.Now().Add(time.Hour)
	if err := os.Chtimes(p, later, later); err != nil {
		t.Fatal(err)
	}
	r := mustImport(t, db, filepath.Dir(filepath.Dir(p)), Options{})
	if r.Unchanged != 1 {
		t.Fatalf("result %+v", r)
	}
	got, _ := db.Get(context.Background(), n.ID)
	if got.Content != "burada düzeltildi" {
		t.Errorf("a copied export overwrote the edit made here: %q", got.Content)
	}
}

func TestANoteThatIsHereDespiteATombstoneIsMatched(t *testing.T) {
	db, n, p := exported(t)
	ctx := context.Background()
	if err := db.Delete(ctx, n.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Absorb(ctx, n); err != nil {
		t.Fatal(err)
	}
	r := mustImport(t, db, filepath.Dir(filepath.Dir(p)), Options{})
	if r.Unchanged != 1 || len(r.Skipped) != 0 {
		t.Fatalf("result %+v", r)
	}
}

func TestHiddenFoldersAndLinksAreSkipped(t *testing.T) {
	db := store(t)
	dir := t.TempDir()
	write(t, dir, ".obsidian/workspace.md", "settings")
	write(t, dir, "sub/.git/x.md", "git")
	write(t, dir, "visible.md", "görünür not")
	outside := write(t, t.TempDir(), "secret.md", "dışarıdaki dosya")
	if err := os.Symlink(outside, filepath.Join(dir, "link.md")); err != nil {
		t.Skip("no symlinks here:", err)
	}
	if err := os.Symlink(filepath.Dir(outside), filepath.Join(dir, "linkdir")); err != nil {
		t.Fatal(err)
	}
	r := mustImport(t, db, dir, Options{ProjectID: "vault"})
	if r.Added != 1 {
		t.Fatalf("result %+v", r)
	}
	if got := all(t, db)[0].Content; got != "görünür not" {
		t.Errorf("imported %q", got)
	}
}

func TestBadFilesAreReportedAndTheRestImported(t *testing.T) {
	db := store(t)
	dir := t.TempDir()
	write(t, dir, "empty.md", "\n\n")
	write(t, dir, "broken.md", "---\nevomem_id: \"nope\"\n---\ntext\n")
	write(t, dir, "big.md", strings.Repeat("a", maxFileBytes+1))
	write(t, dir, "fine.md", "iyi not")

	r := mustImport(t, db, dir, Options{ProjectID: "vault"})
	if r.Added != 1 || len(r.Skipped) != 3 {
		t.Fatalf("result %+v", r)
	}
	for _, s := range r.Skipped {
		if s.Path == "" || s.Reason == "" || strings.Contains(s.Path, dir) {
			t.Errorf("skip %+v should name the file under the folder and why", s)
		}
	}
}

func TestImportNeedsAProjectForForeignFiles(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "a.md", "metin")
	r := mustImport(t, store(t), dir, Options{})
	if r.Added != 0 || len(r.Skipped) != 1 || !strings.Contains(r.Skipped[0].Reason, "project") {
		t.Errorf("a foreign file with no project: %+v", r)
	}
}

func TestImportRefusesAFolderThatIsNotThere(t *testing.T) {
	if _, err := Import(context.Background(), store(t), filepath.Join(t.TempDir(), "nope"), Options{ProjectID: "x"}); err == nil {
		t.Error("no error for a missing folder")
	}
}
