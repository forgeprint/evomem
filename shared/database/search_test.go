package database

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/forgeprint/evomem/shared/models"
)

func TestSearchFindsAWord(t *testing.T) {
	db := openTemp(t)
	ctx := context.Background()

	if err := db.CreateBatch(ctx, []*models.Note{
		newNote("evomem", "the gateway returned a 502 under load"),
		newNote("evomem", "remember to vendor the sqlite driver"),
	}); err != nil {
		t.Fatal(err)
	}

	hits, err := db.Search(ctx, SearchQuery{Text: "gateway"})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 {
		t.Fatalf("got %d hits, want 1", len(hits))
	}
	if !strings.Contains(hits[0].Note.Content, "gateway") {
		t.Errorf("the wrong note matched: %q", hits[0].Note.Content)
	}
	if !strings.Contains(hits[0].Snippet, SnippetOpen+"gateway"+SnippetClose) {
		t.Errorf("the snippet does not mark the match: %q", hits[0].Snippet)
	}
}

// Two words mean both words. An OR here would make every search return
// everything.
func TestSearchTermsAreAnded(t *testing.T) {
	db := openTemp(t)
	ctx := context.Background()

	if err := db.CreateBatch(ctx, []*models.Note{
		newNote("evomem", "sqlite wal mode"),
		newNote("evomem", "sqlite fts5 index"),
	}); err != nil {
		t.Fatal(err)
	}

	hits, err := db.Search(ctx, SearchQuery{Text: "sqlite wal"})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 {
		t.Errorf("got %d hits, want 1", len(hits))
	}
}

func TestSearchFilters(t *testing.T) {
	db := openTemp(t)
	ctx := context.Background()

	a := newNote("evomem", "migration failed")
	b := newNote("pendra", "migration failed")
	c := newNote("evomem", "migration failed")
	c.SourceType = models.SourceTelegram
	if err := db.CreateBatch(ctx, []*models.Note{a, b, c}); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		q    SearchQuery
		want int
	}{
		{"everything", SearchQuery{Text: "migration"}, 3},
		{"one project", SearchQuery{Text: "migration", ProjectID: "evomem"}, 2},
		{"one source", SearchQuery{Text: "migration", SourceType: models.SourceTelegram}, 1},
		{"both", SearchQuery{Text: "migration", ProjectID: "pendra", SourceType: models.SourceTelegram}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			hits, err := db.Search(ctx, tc.q)
			if err != nil {
				t.Fatal(err)
			}
			if len(hits) != tc.want {
				t.Errorf("got %d hits, want %d", len(hits), tc.want)
			}
		})
	}
}

// The index is an external content table, which SQLite does not keep in step
// on its own. These three tests are what prove the triggers are there.
func TestSearchSeesANewNote(t *testing.T) {
	db := openTemp(t)
	ctx := context.Background()

	if err := db.Create(ctx, newNote("evomem", "kelime")); err != nil {
		t.Fatal(err)
	}
	hits, err := db.Search(ctx, SearchQuery{Text: "kelime"})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 {
		t.Errorf("got %d hits, want 1", len(hits))
	}
}

func TestSearchFollowsAnUpdate(t *testing.T) {
	db := openTemp(t)
	ctx := context.Background()

	n := newNote("evomem", "eskikelime")
	if err := db.Create(ctx, n); err != nil {
		t.Fatal(err)
	}
	n.Content = "yenikelime"
	if err := db.Update(ctx, n); err != nil {
		t.Fatal(err)
	}

	hits, err := db.Search(ctx, SearchQuery{Text: "yenikelime"})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 {
		t.Errorf("the new text is not searchable: %d hits", len(hits))
	}

	hits, err = db.Search(ctx, SearchQuery{Text: "eskikelime"})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 0 {
		t.Errorf("the old text is still in the index: %d hits", len(hits))
	}
}

func TestSearchForgetsADeletedNote(t *testing.T) {
	db := openTemp(t)
	ctx := context.Background()

	n := newNote("evomem", "silinenkelime")
	if err := db.Create(ctx, n); err != nil {
		t.Fatal(err)
	}
	if err := db.Delete(ctx, n.ID); err != nil {
		t.Fatal(err)
	}

	hits, err := db.Search(ctx, SearchQuery{Text: "silinenkelime"})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 0 {
		t.Errorf("a deleted note is still searchable: %d hits", len(hits))
	}
}

// The text in a search box is not an FTS5 expression. Every one of these is
// valid in that query language and would be a syntax error, a wrong answer, or
// a column filter if it were passed through.
func TestSearchSurvivesFTSSyntax(t *testing.T) {
	db := openTemp(t)
	ctx := context.Background()

	if err := db.Create(ctx, newNote("evomem", "the deploy broke at midnight")); err != nil {
		t.Fatal(err)
	}

	for _, text := range []string{
		`"`,
		`deploy"`,
		`deploy OR`,
		`AND`,
		`NOT deploy`,
		`NEAR(deploy broke`,
		`(deploy`,
		`deploy)`,
		`content:deploy`,
		`deploy*`,
		`-deploy`,
		`deploy^2`,
		`it's`,
		`***`,
		`düğüm's "quoted" (thing)`,
	} {
		if _, err := db.Search(ctx, SearchQuery{Text: text}); err != nil {
			t.Errorf("Search(%q) failed: %v", text, err)
		}
	}
}

// A search for punctuation alone has nothing to look for. That is an empty
// result, not an error, and must not reach SQLite as an empty MATCH.
func TestSearchEmptyQuery(t *testing.T) {
	db := openTemp(t)
	ctx := context.Background()

	if err := db.Create(ctx, newNote("evomem", "bir sey")); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"", "   ", "!!!", `"" ()`} {
		hits, err := db.Search(ctx, SearchQuery{Text: text})
		if err != nil {
			t.Errorf("Search(%q) failed: %v", text, err)
		}
		if len(hits) != 0 {
			t.Errorf("Search(%q) returned %d hits", text, len(hits))
		}
	}
}

func TestSearchPrefix(t *testing.T) {
	db := openTemp(t)
	ctx := context.Background()

	if err := db.Create(ctx, newNote("evomem", "synchronisation pipeline")); err != nil {
		t.Fatal(err)
	}

	hits, err := db.Search(ctx, SearchQuery{Text: "synchro", Prefix: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 {
		t.Errorf("a prefix search found %d hits, want 1", len(hits))
	}

	hits, err = db.Search(ctx, SearchQuery{Text: "synchro"})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 0 {
		t.Errorf("a whole-word search matched a prefix: %d hits", len(hits))
	}
}

// The tokenizer folds a diacritic onto its base letter, so a Turkish note is
// findable from a keyboard that is not set up for one.
func TestSearchFoldsDiacritics(t *testing.T) {
	db := openTemp(t)
	ctx := context.Background()

	if err := db.Create(ctx, newNote("evomem", "düğüm çözülemedi")); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"düğüm", "dugum", "DUGUM", "çözülemedi", "cozulemedi"} {
		hits, err := db.Search(ctx, SearchQuery{Text: text})
		if err != nil {
			t.Fatal(err)
		}
		if len(hits) != 1 {
			t.Errorf("Search(%q) found %d hits, want 1", text, len(hits))
		}
	}
}

// The one place the two backends genuinely disagree, and it is measured
// here rather than left for somebody to report as a bug.
//
// On SQLite, ı is its own letter in Unicode — not an i carrying a mark — so
// unicode61 decomposes nothing and "veritabani" does not find "veritabanı"
// (ADR-0003). On PostgreSQL, unaccent's rules do map ı to i, so the same
// search finds it. That is the better answer for Turkish and it costs
// nothing, so it is kept rather than crippled to match; ADR-0028 records
// the difference.
func TestSearchFoldsDotlessIOnBothBackends(t *testing.T) {
	db := openTemp(t)
	ctx := context.Background()

	n := newNote("evomem", "veritabanı kilitlendi")
	if err := db.Create(ctx, n); err != nil {
		t.Fatal(err)
	}

	for _, query := range []string{"veritabanı", "veritabani", "VERITABANI", "veritaban"} {
		hits, err := db.Search(ctx, SearchQuery{Text: query, Prefix: query == "veritaban"})
		if err != nil {
			t.Fatal(err)
		}
		if len(hits) != 1 {
			t.Errorf("%q found %d hits, want 1", query, len(hits))
			continue
		}
		// The snippet is the note as written, with the match marked.
		if !strings.Contains(hits[0].Snippet, SnippetOpen+"veritabanı"+SnippetClose) {
			t.Errorf("%q: snippet %q does not mark the word as written", query, hits[0].Snippet)
		}
	}

	// An edit is folded too, and the old words are gone from the index.
	n.Content = "sığınak hazır"
	if err := db.Update(ctx, n); err != nil {
		t.Fatal(err)
	}
	if hits, _ := db.Search(ctx, SearchQuery{Text: "siginak"}); len(hits) != 1 {
		t.Errorf("the edited note is not found folded: %d hits", len(hits))
	}
	if hits, _ := db.Search(ctx, SearchQuery{Text: "veritabani"}); len(hits) != 0 {
		t.Errorf("the old content is still in the index: %d hits", len(hits))
	}
}

// Rebuilding the index from the table has to fold the same way the triggers
// do, or the first repair would quietly undo the fold.
func TestRebuildingTheIndexKeepsTheFold(t *testing.T) {
	db := openTemp(t)
	ctx := context.Background()
	if err := db.Create(ctx, newNote("evomem", "veritabanı kilitlendi")); err != nil {
		t.Fatal(err)
	}
	if err := db.RebuildIndex(ctx); err != nil {
		t.Fatal(err)
	}
	if hits, _ := db.Search(ctx, SearchQuery{Text: "veritabani"}); len(hits) != 1 {
		t.Fatalf("after a rebuild, %d hits", len(hits))
	}
}

// A better match comes first, and the score a caller compares is the right way
// round.
func TestSearchRanksAndScores(t *testing.T) {
	db := openTemp(t)
	ctx := context.Background()

	if err := db.CreateBatch(ctx, []*models.Note{
		newNote("evomem", "a passing mention of locking"),
		newNote("evomem", "locking locking locking, all about locking"),
	}); err != nil {
		t.Fatal(err)
	}

	hits, err := db.Search(ctx, SearchQuery{Text: "locking"})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 2 {
		t.Fatalf("got %d hits, want 2", len(hits))
	}
	if !strings.HasPrefix(hits[0].Note.Content, "locking locking") {
		t.Errorf("the weaker match came first: %q", hits[0].Note.Content)
	}
	if hits[0].Score < hits[1].Score {
		t.Errorf("scores are %v and %v; a better hit must score higher",
			hits[0].Score, hits[1].Score)
	}
}

func TestSearchPaging(t *testing.T) {
	db := openTemp(t)
	ctx := context.Background()

	var notes []*models.Note
	for i := 0; i < 10; i++ {
		notes = append(notes, newNote("evomem", "ortak kelime ve ayrica farkli"))
	}
	if err := db.CreateBatch(ctx, notes); err != nil {
		t.Fatal(err)
	}

	first, err := db.Search(ctx, SearchQuery{Text: "ortak", Limit: 3})
	if err != nil {
		t.Fatal(err)
	}
	second, err := db.Search(ctx, SearchQuery{Text: "ortak", Limit: 3, Offset: 3})
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 3 || len(second) != 3 {
		t.Fatalf("pages are %d and %d long", len(first), len(second))
	}
	for _, a := range first {
		for _, b := range second {
			if a.Note.ID == b.Note.ID {
				t.Errorf("%s is on both pages", a.Note.ID)
			}
		}
	}
}

// The index is derived, so it can always be thrown away and rebuilt. This is
// the escape hatch if it ever disagrees with the table.
func TestRebuildIndex(t *testing.T) {
	skipOnPostgres(t, "there is no index to rebuild: the GIN index is over an expression on notes.content, so it cannot fall out of step the way an FTS5 external-content table can")
	db := openTemp(t)
	ctx := context.Background()

	if err := db.Create(ctx, newNote("evomem", "yeniden kurulacak")); err != nil {
		t.Fatal(err)
	}
	if _, err := db.write.ExecContext(ctx, `DELETE FROM notes_fts`); err != nil {
		t.Fatal(err)
	}
	if err := db.RebuildIndex(ctx); err != nil {
		t.Fatal(err)
	}

	hits, err := db.Search(ctx, SearchQuery{Text: "kurulacak"})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 {
		t.Errorf("after a rebuild the search found %d hits, want 1", len(hits))
	}
}

// What a person typed becomes terms, in both query languages. The point is
// that nothing a chat message can contain reaches either one as syntax: an
// unbalanced quote, a NEAR, a colon, an apostrophe are all just characters
// to drop.
func TestSearchTerms(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"gateway", []string{"gateway"}},
		{"two words", []string{"two", "words"}},
		{`it's a "trap"`, []string{"it", "s", "a", "trap"}},
		{"NEAR(a b)", []string{"NEAR", "a", "b"}},
		{"", nil},
		{"!!! ???", nil},
		{"EVO-12", []string{"EVO", "12"}},
		{"düğüm", []string{"düğüm"}},
		// A colon is to_tsquery's prefix marker and would be syntax
		// if it got through.
		{"a:*", []string{"a"}},
	}
	for _, c := range cases {
		got := searchTerms(c.in)
		if len(got) != len(c.want) {
			t.Errorf("searchTerms(%q) = %q, want %q", c.in, got, c.want)
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("searchTerms(%q) = %q, want %q", c.in, got, c.want)
				break
			}
		}
	}
}

// The expressions each builder makes out of those terms. Checked as strings
// because the difference between the two query languages is the thing this
// step is about, and a shape that drifts is a query that stops using its
// index or stops meaning AND.
func TestTheTwoQueryLanguages(t *testing.T) {
	terms := [][]string{{"iki", "kelime"}}

	sqlite, sqliteArgs := sqliteSearch(terms, SearchQuery{})
	if !strings.Contains(sqlite, "notes_fts MATCH ?") {
		t.Errorf("the FTS5 query lost its MATCH:\n%s", sqlite)
	}
	if sqliteArgs[3] != `("iki" AND "kelime")` {
		t.Errorf("FTS5 terms are not ANDed: %q", sqliteArgs[3])
	}

	postgres, args := postgresSearch(terms, SearchQuery{})
	if !strings.Contains(postgres, "to_tsquery('evomem', ?)") {
		t.Errorf("the PostgreSQL query lost its tsquery:\n%s", postgres)
	}
	// The index is over to_tsvector('evomem', content) and PostgreSQL
	// only uses an index when the expression matches exactly.
	if !strings.Contains(postgres, "to_tsvector('evomem', n.content) @@") {
		t.Errorf("the PostgreSQL query would not use its index:\n%s", postgres)
	}
	if args[1] != "(iki & kelime)" {
		t.Errorf("terms are not ANDed: %q", args[1])
	}

	withPrefix, prefixArgs := postgresSearch(terms, SearchQuery{Prefix: true})
	if prefixArgs[1] != "(iki & kelime:*)" {
		t.Errorf("prefix marks the wrong thing: %q", prefixArgs[1])
	}
	_ = withPrefix

	// The fallback's groups: each ANDed, joined by OR.
	groups := allButOne([]string{"bir", "iki", "üç"})
	_, sqliteArgs = sqliteSearch(groups, SearchQuery{})
	if want := `("iki" AND "üç") OR ("bir" AND "üç") OR ("bir" AND "iki")`; sqliteArgs[3] != want {
		t.Errorf("FTS5 fallback is %q, want %q", sqliteArgs[3], want)
	}
	_, args = postgresSearch(groups, SearchQuery{})
	if want := "(iki & üç) | (bir & üç) | (bir & iki)"; args[1] != want {
		t.Errorf("tsquery fallback is %q, want %q", args[1], want)
	}
	if allButOne([]string{"Kahve", "kahve", "falı"}) != nil {
		t.Error("a repeated word counted twice toward the three a fallback needs")
	}
}

// A store from before the fold has an index of the content as written and
// triggers that keep it that way. Opening it with this build replaces both.
func TestAnOlderStoreIsReindexedFolded(t *testing.T) {
	if onPostgres() {
		t.Skip("PostgreSQL's configuration has always folded ı")
	}
	path := filepath.Join(t.TempDir(), "evomem.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := db.Create(ctx, newNote("evomem", "veritabanı kilitlendi")); err != nil {
		t.Fatal(err)
	}
	// Put it back the way schema 6 left it.
	for _, statement := range []string{
		`DROP TRIGGER notes_fts_insert`,
		`DROP TRIGGER notes_fts_delete`,
		`DROP TRIGGER notes_fts_update`,
		`CREATE TRIGGER notes_fts_insert AFTER INSERT ON notes BEGIN
			INSERT INTO notes_fts(rowid, content) VALUES (new.rowid, new.content);
		END`,
		`INSERT INTO notes_fts(notes_fts) VALUES('rebuild')`,
		`UPDATE meta SET value = '6' WHERE key = 'schema_version'`,
	} {
		if _, err := db.write.ExecContext(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	if hits, _ := db.Search(ctx, SearchQuery{Text: "veritabani"}); len(hits) != 0 {
		t.Fatal("the setup did not unfold the index")
	}
	db.Close()

	db, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if hits, _ := db.Search(ctx, SearchQuery{Text: "veritabani"}); len(hits) != 1 {
		t.Fatalf("after the upgrade, %d hits", len(hits))
	}
	// And the triggers are the folding ones: a new note is folded too.
	if err := db.Create(ctx, newNote("evomem", "sığınak")); err != nil {
		t.Fatal(err)
	}
	if hits, _ := db.Search(ctx, SearchQuery{Text: "siginak"}); len(hits) != 1 {
		t.Fatalf("a note written after the upgrade is not folded")
	}
}

// When no note holds every word, a note that holds all but one is the next
// best answer, and it is marked as that (ADR-0045 §1). A note holding fewer
// is not: one shared word is how a search about nothing finds something.
func TestSearchFallsBackToAllButOneWord(t *testing.T) {
	db := openTemp(t)
	ctx := context.Background()

	if err := db.CreateBatch(ctx, []*models.Note{
		newNote("evomem", "telegram webhook secret must match the setting"),
		newNote("evomem", "the telegram tunnel has to be running"),
	}); err != nil {
		t.Fatal(err)
	}

	hits, err := db.Search(ctx, SearchQuery{Text: "telegram webhook secret mismatch"})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 {
		t.Fatalf("got %d hits, want the one note missing one word", len(hits))
	}
	if !strings.Contains(hits[0].Note.Content, "webhook secret") {
		t.Errorf("the wrong note: %q", hits[0].Note.Content)
	}
	if !hits[0].Partial {
		t.Error("a note missing a word is not marked partial")
	}
}

// Two words less one is one word, which is any note sharing a word.
func TestSearchFallbackNeedsThreeWords(t *testing.T) {
	db := openTemp(t)
	ctx := context.Background()

	if err := db.CreateBatch(ctx, []*models.Note{newNote("evomem", "ofise yeni kahve makinesi geldi")}); err != nil {
		t.Fatal(err)
	}
	hits, err := db.Search(ctx, SearchQuery{Text: "kahve falı"})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 0 {
		t.Errorf("a two-word query fell back to one word: %d hits", len(hits))
	}
}

// The fallback is for when nothing matches. A full match is never mixed with
// partial ones, and is not marked.
func TestSearchFullMatchesComeAlone(t *testing.T) {
	db := openTemp(t)
	ctx := context.Background()

	if err := db.CreateBatch(ctx, []*models.Note{
		newNote("evomem", "sqlite wal checkpoint"),
		newNote("evomem", "sqlite wal mode"),
	}); err != nil {
		t.Fatal(err)
	}
	hits, err := db.Search(ctx, SearchQuery{Text: "sqlite wal checkpoint"})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].Partial {
		t.Fatalf("got %d hits (partial %v), want the one full match", len(hits), len(hits) > 0 && hits[0].Partial)
	}

	// A page past the full matches is empty, not a page of partial ones.
	hits, err = db.Search(ctx, SearchQuery{Text: "sqlite wal checkpoint", Offset: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 0 {
		t.Errorf("the second page of a search with one full match has %d hits", len(hits))
	}
}

// A partial search pages like any other.
func TestSearchFallbackPages(t *testing.T) {
	db := openTemp(t)
	ctx := context.Background()

	var notes []*models.Note
	for i := 0; i < 5; i++ {
		notes = append(notes, newNote("evomem", "ortak kelime burada"))
	}
	if err := db.CreateBatch(ctx, notes); err != nil {
		t.Fatal(err)
	}
	first, err := db.Search(ctx, SearchQuery{Text: "ortak kelime yok", Limit: 3})
	if err != nil {
		t.Fatal(err)
	}
	second, err := db.Search(ctx, SearchQuery{Text: "ortak kelime yok", Limit: 3, Offset: 3})
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 3 || len(second) != 2 {
		t.Fatalf("pages are %d and %d long, want 3 and 2", len(first), len(second))
	}
	for _, h := range append(first, second...) {
		if !h.Partial {
			t.Error("a hit on a partial page is not marked partial")
		}
	}
}

// Search as you type and a query of many words do not fall back: half a word
// is not missing, and a long query would mean a long expression.
func TestSearchFallbackIsNotForPrefixOrLongQueries(t *testing.T) {
	db := openTemp(t)
	ctx := context.Background()

	if err := db.CreateBatch(ctx, []*models.Note{
		newNote("evomem", "bir iki üç dört beş altı yedi sekiz"),
	}); err != nil {
		t.Fatal(err)
	}
	for _, q := range []SearchQuery{
		{Text: "bir iki yok", Prefix: true},
		{Text: "bir iki üç dört beş altı yedi sekiz dokuz"},
	} {
		hits, err := db.Search(ctx, q)
		if err != nil {
			t.Fatal(err)
		}
		if len(hits) != 0 {
			t.Errorf("%+v fell back: %d hits", q, len(hits))
		}
	}
}
