package database

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/forgeprint/evomem/shared/models"
)

func substringHits(t *testing.T, db *DB, q SearchQuery) []SearchHit {
	t.Helper()
	hits, err := db.SearchSubstring(context.Background(), q)
	if err != nil {
		t.Fatal(err)
	}
	return hits
}

// Part of a word is found, which the word index cannot do: it knows
// veritabanı and token, not veritaban and tok (ADR-0045 §3).
func TestSearchSubstringFindsPartOfAWord(t *testing.T) {
	db := openTemp(t)
	ctx := context.Background()

	if err := db.CreateBatch(ctx, []*models.Note{
		newNote("evomem", "Veritabanı kilitlendi, ikinci yazma bekledi"),
		newNote("evomem", "webhook secret_token must match EVOMEM_TELEGRAM_SECRET"),
		newNote("evomem", "ofise yeni kahve makinesi geldi"),
		newNote("evomem", "İptal edilen sipariş Iğdır deposunda"),
	}); err != nil {
		t.Fatal(err)
	}

	for _, c := range []struct{ query, want string }{
		// ı is a letter of its own here, on both backends: the query
		// keeps it, and it finds the content that has it.
		{"veritabanı", "Veritabanı"},
		{"tabanı kilit", "Veritabanı"},
		// İ is i, because PostgreSQL's ILIKE lowers it to i and the
		// two backends have to agree.
		{"ipta", "İptal"},
		{"İPTAL", "İptal"},
		{"sipariş", "sipariş"},
		{"veritaban", "Veritabanı"},
		{"kilitlen", "kilitlendi"},
		{"VERITABAN", "Veritabanı"},
		{"secret_tok", "secret_token"},
		{"Library veritaban", ""},
	} {
		hits := substringHits(t, db, SearchQuery{Text: c.query})
		if c.want == "" {
			if len(hits) != 0 {
				t.Errorf("%q: %d hits, want none: every part has to be there", c.query, len(hits))
			}
			continue
		}
		if len(hits) != 1 || !strings.Contains(hits[0].Note.Content, c.want) {
			t.Errorf("%q: %d hits, want the note with %q", c.query, len(hits), c.want)
		}
	}
}

// Under three characters there is no trigram to look up. Leaving such a
// part out would find notes that hold only the rest, so the query finds
// nothing here; the word index still answers it.
func TestSearchSubstringRefusesShortParts(t *testing.T) {
	db := openTemp(t)
	ctx := context.Background()

	if err := db.CreateBatch(ctx, []*models.Note{
		newNote("evomem", "CI hatası: dart format"),
		newNote("evomem", "ofise kahve geldi"),
	}); err != nil {
		t.Fatal(err)
	}
	for _, query := range []string{"CI hatas", "kahve mi", "ab"} {
		if hits := substringHits(t, db, SearchQuery{Text: query}); len(hits) != 0 {
			t.Errorf("%q found %d notes by its longer parts alone", query, len(hits))
		}
	}
	if hits := substringHits(t, db, SearchQuery{Text: "hatas"}); len(hits) != 1 {
		t.Errorf("hatas: %d hits", len(hits))
	}
}

// The snippet marks where the part was found, as the word index's does.
func TestSearchSubstringSnippetMarksTheMatch(t *testing.T) {
	db := openTemp(t)
	ctx := context.Background()

	if err := db.Create(ctx, newNote("evomem", "Dün akşam Veritabanı kilitlendi")); err != nil {
		t.Fatal(err)
	}
	hits := substringHits(t, db, SearchQuery{Text: "veritaban"})
	if len(hits) != 1 {
		t.Fatalf("%d hits", len(hits))
	}
	if want := SnippetOpen + "Veritaban" + SnippetClose + "ı"; !strings.Contains(hits[0].Snippet, want) {
		t.Errorf("snippet %q does not contain %q", hits[0].Snippet, want)
	}
}

// The index follows every write, as the word index does.
func TestSearchSubstringFollowsWrites(t *testing.T) {
	db := openTemp(t)
	ctx := context.Background()

	n := newNote("evomem", "launchd ajanı plist dosyasından başlıyor")
	if err := db.Create(ctx, n); err != nil {
		t.Fatal(err)
	}
	if hits := substringHits(t, db, SearchQuery{Text: "launch"}); len(hits) != 1 {
		t.Fatalf("a new note: %d hits", len(hits))
	}

	n.Content = "systemd birimi başlatıyor"
	if err := db.Update(ctx, n); err != nil {
		t.Fatal(err)
	}
	if hits := substringHits(t, db, SearchQuery{Text: "launch"}); len(hits) != 0 {
		t.Errorf("the old content is still found after an update")
	}
	if hits := substringHits(t, db, SearchQuery{Text: "systemd"}); len(hits) != 1 {
		t.Errorf("the new content is not found after an update")
	}

	if err := db.Delete(ctx, n.ID); err != nil {
		t.Fatal(err)
	}
	if hits := substringHits(t, db, SearchQuery{Text: "systemd"}); len(hits) != 0 {
		t.Errorf("a deleted note is still found")
	}
}

// Narrowing and paging work as they do for the word index.
func TestSearchSubstringFiltersAndPages(t *testing.T) {
	db := openTemp(t)
	ctx := context.Background()

	var notes []*models.Note
	for i := 0; i < 4; i++ {
		notes = append(notes, newNote("evomem", "ortak parçalı kelime"))
	}
	notes = append(notes, newNote("pendra", "ortak parçalı kelime"))
	if err := db.CreateBatch(ctx, notes); err != nil {
		t.Fatal(err)
	}

	if hits := substringHits(t, db, SearchQuery{Text: "parçal", ProjectID: "pendra"}); len(hits) != 1 {
		t.Errorf("narrowed to one project: %d hits", len(hits))
	}
	first := substringHits(t, db, SearchQuery{Text: "parçal", Limit: 3})
	second := substringHits(t, db, SearchQuery{Text: "parçal", Limit: 3, Offset: 3})
	if len(first) != 3 || len(second) != 2 {
		t.Fatalf("pages are %d and %d long, want 3 and 2", len(first), len(second))
	}
	for _, a := range first {
		for _, b := range second {
			if a.Note.ID == b.Note.ID {
				t.Errorf("%s is on both pages", a.Note.ID)
			}
		}
	}
}

// A store from schema 7 has no substring index. Opening it with this build
// creates one and fills it from the notes already there.
func TestASchema7StoreGetsTheSubstringIndex(t *testing.T) {
	if onPostgres() {
		t.Skip("PostgreSQL's index is declarative: CREATE INDEX IF NOT EXISTS on open")
	}
	path := filepath.Join(t.TempDir(), "evomem.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := db.Create(ctx, newNote("evomem", "Veritabanı kilitlendi")); err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{
		`DROP TRIGGER notes_tri_insert`,
		`DROP TRIGGER notes_tri_delete`,
		`DROP TRIGGER notes_tri_update`,
		`DROP TABLE notes_tri`,
		`UPDATE meta SET value = '7' WHERE key = 'schema_version'`,
	} {
		if _, err := db.write.ExecContext(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	db.Close()

	db, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if v, _ := db.SchemaVersion(ctx); v != schemaVersion {
		t.Errorf("schema %d after the upgrade, want %d", v, schemaVersion)
	}
	if hits := substringHits(t, db, SearchQuery{Text: "veritaban"}); len(hits) != 1 {
		t.Fatalf("a note from before the upgrade: %d hits", len(hits))
	}
	if err := db.Create(ctx, newNote("evomem", "sonradan yazılan not")); err != nil {
		t.Fatal(err)
	}
	if hits := substringHits(t, db, SearchQuery{Text: "sonrada"}); len(hits) != 1 {
		t.Fatalf("a note written after the upgrade: %d hits", len(hits))
	}
}

// RebuildIndex repairs the substring index too.
func TestRebuildIndexRefillsTheSubstringIndex(t *testing.T) {
	skipOnPostgres(t, "the trigram GIN index is over notes.content and cannot fall out of step")
	db := openTemp(t)
	ctx := context.Background()

	if err := db.Create(ctx, newNote("evomem", "yeniden kurulacak")); err != nil {
		t.Fatal(err)
	}
	if _, err := db.write.ExecContext(ctx, `INSERT INTO notes_tri(notes_tri) VALUES('delete-all')`); err != nil {
		t.Fatal(err)
	}
	if hits := substringHits(t, db, SearchQuery{Text: "kurulac"}); len(hits) != 0 {
		t.Fatal("the setup did not empty the index")
	}
	if err := db.RebuildIndex(ctx); err != nil {
		t.Fatal(err)
	}
	if hits := substringHits(t, db, SearchQuery{Text: "kurulac"}); len(hits) != 1 {
		t.Errorf("after a rebuild, %d hits", len(hits))
	}
}

func TestSubstringSnippet(t *testing.T) {
	for _, c := range []struct{ content, want string }{
		{"Dün Veritabanı kilitlendi", "Dün [Veritaban]ı kilitlendi"},
		{"nothing here", "nothing here"},
		{strings.Repeat("a ", 100) + "hedef" + strings.Repeat(" b", 100), "[hedef]"},
	} {
		got := substringSnippet(c.content, []string{"veritaban", "hedef"})
		if !strings.Contains(got, c.want) {
			t.Errorf("substringSnippet(%.20q…) = %q, want it to contain %q", c.content, got, c.want)
		}
		if len([]rune(got)) > 2*substringSnippetRunes+len("[]……")+len("veritaban") {
			t.Errorf("a snippet of %d runes", len([]rune(got)))
		}
	}
}

// A PostgreSQL role that may not create pg_trgm still opens its store; this
// one search says it is off, and the rest works.
func TestAStoreWithoutTrigramsOpens(t *testing.T) {
	if !onPostgres() {
		t.Skip("SQLite's trigram tokenizer is compiled in")
	}
	saved := postgresSubstringSchema
	postgresSubstringSchema = []string{`CREATE EXTENSION IF NOT EXISTS evomem_no_such_extension`}
	t.Cleanup(func() { postgresSubstringSchema = saved })

	db := openTemp(t)
	ctx := context.Background()
	if err := db.Create(ctx, newNote("evomem", "veritabanı kilitlendi")); err != nil {
		t.Fatal(err)
	}
	if hits, err := db.Search(ctx, SearchQuery{Text: "kilitlendi"}); err != nil || len(hits) != 1 {
		t.Fatalf("search by words: %d hits, %v", len(hits), err)
	}
	if _, err := db.SearchSubstring(ctx, SearchQuery{Text: "kilitlen"}); !errors.Is(err, ErrSubstringOff) {
		t.Fatalf("err %v, want ErrSubstringOff", err)
	}
}
