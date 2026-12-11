package markdown

import (
	"errors"
	"path"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/forgeprint/evomem/shared/models"
)

func sample() *models.Note {
	at := time.Date(2026, 12, 6, 10, 0, 0, 123456789, time.UTC)
	return &models.Note{
		ID:         models.NewULID(),
		ProjectID:  `evo "mem"`,
		Content:    "Veritabanı kilitlendi.\n\n---\n\nİkinci paragraf: \"tırnak\" ve \\ ters bölü.",
		SourceType: models.SourceTelegram,
		CreatedAt:  at,
		UpdatedAt:  at.Add(5 * time.Minute),
		Metadata:   map[string]any{"tainted": true, "origin": "telegram", "chat": map[string]any{"id": float64(42)}},
	}
}

func TestARoundTripLosesNothing(t *testing.T) {
	n := sample()
	data, err := Encode(n)
	if err != nil {
		t.Fatal(err)
	}
	f, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if !f.Ours {
		t.Fatal("an exported file was not recognised as evomem's own")
	}
	got := f.Note
	if got.ID != n.ID || got.ProjectID != n.ProjectID || got.SourceType != n.SourceType ||
		got.Content != n.Content || !got.CreatedAt.Equal(n.CreatedAt) || !got.UpdatedAt.Equal(n.UpdatedAt) {
		t.Errorf("round trip changed the note:\n got %+v\nwant %+v", got, n)
	}
	if !reflect.DeepEqual(got.Metadata, n.Metadata) {
		t.Errorf("metadata %v, want %v", got.Metadata, n.Metadata)
	}
}

func TestEveryValueIsOneQuotedLine(t *testing.T) {
	n := sample()
	n.ProjectID = "line\nbreak"
	data, err := Encode(n)
	if err != nil {
		t.Fatal(err)
	}
	header := strings.SplitN(string(data), "\n---\n", 2)[0]
	for _, line := range strings.Split(header, "\n")[1:] {
		name, value, ok := strings.Cut(line, ": ")
		if !ok || !strings.HasPrefix(name, "evomem_") || !strings.HasPrefix(value, `"`) || !strings.HasSuffix(value, `"`) {
			t.Errorf("header line %q is not one quoted evomem_ value", line)
		}
	}
	f, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if f.Note.ProjectID != n.ProjectID {
		t.Errorf("project %q, want %q", f.Note.ProjectID, n.ProjectID)
	}
}

const obsidian = "---\ntags:\n  - db\n  - evomem_id: not ours\naliases: [kilit]\n---\n\n# Kilit\n\nVeritabanı kilitlendi.\n"

func TestAForeignHeaderIsKeptRawAndLeftOutOfTheContent(t *testing.T) {
	f, err := Decode([]byte(obsidian))
	if err != nil {
		t.Fatal(err)
	}
	if f.Ours {
		t.Error("an indented evomem_ line made a foreign file evomem's own")
	}
	if want := "# Kilit\n\nVeritabanı kilitlendi."; f.Note.Content != want {
		t.Errorf("content %q, want %q", f.Note.Content, want)
	}
	if want := "tags:\n  - db\n  - evomem_id: not ours\naliases: [kilit]"; f.FrontMatter != want {
		t.Errorf("front matter %q, want %q", f.FrontMatter, want)
	}
	if got, _ := f.Note.MetaString(MetaFrontMatter); got != f.FrontMatter {
		t.Errorf("metadata front matter %q", got)
	}
}

func TestAForeignHeaderGoesBackOutOnExport(t *testing.T) {
	f, err := Decode([]byte(obsidian))
	if err != nil {
		t.Fatal(err)
	}
	n := f.Note
	n.ID, n.ProjectID, n.SourceType = models.NewULID(), "evomem", models.SourceMarkdown
	n.CreatedAt, n.UpdatedAt = time.Now().UTC(), time.Now().UTC()
	data, err := Encode(n)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "\ntags:\n  - db\n  - evomem_id: not ours\naliases: [kilit]\n---\n") {
		t.Errorf("the vault's own properties were not written back:\n%s", data)
	}
	if strings.Contains(string(data), MetaFrontMatter) {
		t.Errorf("the raw header was written twice, once inside the metadata:\n%s", data)
	}
	back, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := back.Note.MetaString(MetaFrontMatter); got != f.FrontMatter {
		t.Errorf("front matter after a round trip %q, want %q", got, f.FrontMatter)
	}
}

func TestAHeaderIsOnlyAtTheTop(t *testing.T) {
	for name, c := range map[string]struct{ in, content, front string }{
		"none":           {"just text\n", "just text", ""},
		"after a line":   {"\n---\na: b\n---\nx\n", "---\na: b\n---\nx", ""},
		"never closed":   {"---\na: b\nno end\n", "---\na: b\nno end", ""},
		"rule in body":   {"text\n\n---\n\nmore\n", "text\n\n---\n\nmore", ""},
		"crlf and bom":   {"\ufeff---\r\na: b\r\n---\r\nline one\r\nline two\r\n", "line one\nline two", "a: b"},
		"trailing space": {"--- \na: b\n---  \nbody", "body", "a: b"},
		"empty header":   {"---\n---\nbody", "body", ""},
	} {
		f, err := Decode([]byte(c.in))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if f.Note.Content != c.content || f.FrontMatter != c.front {
			t.Errorf("%s: content %q front %q, want %q %q", name, f.Note.Content, f.FrontMatter, c.content, c.front)
		}
	}
}

func TestABrokenEvomemHeaderIsAnError(t *testing.T) {
	good, err := Encode(sample())
	if err != nil {
		t.Fatal(err)
	}
	for name, mutate := range map[string]func(string) string{
		"bad id":       func(s string) string { return replaceLine(s, "evomem_id", `evomem_id: "not-a-ulid"`) },
		"no project":   func(s string) string { return replaceLine(s, "evomem_project", "") },
		"bad time":     func(s string) string { return replaceLine(s, "evomem_updated_at", `evomem_updated_at: "yesterday"`) },
		"open quote":   func(s string) string { return replaceLine(s, "evomem_source_type", `evomem_source_type: 'telegram`) },
		"nested":       func(s string) string { return replaceLine(s, "evomem_metadata", "evomem_metadata:\n  tainted: true") },
		"bad metadata": func(s string) string { return replaceLine(s, "evomem_metadata", `evomem_metadata: "[1,2]"`) },
		"no content":   func(s string) string { return strings.SplitN(s, "\n---\n", 2)[0] + "\n---\n\n" },
	} {
		if _, err := Decode([]byte(mutate(string(good)))); !errors.Is(err, ErrNotANote) {
			t.Errorf("%s: err %v, want ErrNotANote", name, err)
		}
	}
}

func TestAnEmptyForeignFileIsNotANote(t *testing.T) {
	for _, in := range []string{"", "  \n", "---\ntags: [x]\n---\n\n"} {
		if _, err := Decode([]byte(in)); !errors.Is(err, ErrNotANote) {
			t.Errorf("%q: err %v, want ErrNotANote", in, err)
		}
	}
}

func TestOwnValuesMayBeUnquotedOrSingleQuoted(t *testing.T) {
	n := sample()
	n.Metadata = map[string]any{"k": "it's"}
	data, err := Encode(n)
	if err != nil {
		t.Fatal(err)
	}
	s := replaceLine(string(data), "evomem_project", "evomem_project: 'evo ''mem'''")
	s = replaceLine(s, "evomem_source_type", "evomem_source_type: telegram")
	s = replaceLine(s, "evomem_metadata", `evomem_metadata: '{"k":"it''s"}'`)
	f, err := Decode([]byte(s))
	if err != nil {
		t.Fatal(err)
	}
	if f.Note.ProjectID != "evo 'mem'" || f.Note.SourceType != models.SourceTelegram || f.Note.Metadata["k"] != "it's" {
		t.Errorf("note %+v", f.Note)
	}
}

func TestAKeptHeaderCannotForgeEvomemLines(t *testing.T) {
	n := sample()
	n.Metadata = map[string]any{MetaFrontMatter: "tags: [x]\nevomem_id: \"" + models.NewULID() + "\"\n---\nevomem_project: \"other\""}
	data, err := Encode(n)
	if err != nil {
		t.Fatal(err)
	}
	f, err := Decode(data)
	if err != nil {
		t.Fatalf("%v\n%s", err, data)
	}
	if f.Note.ID != n.ID || f.Note.ProjectID != n.ProjectID || f.Note.Content != n.Content {
		t.Errorf("the kept header changed the note:\n%s", data)
	}
	if !strings.Contains(f.FrontMatter, "tags: [x]") || !strings.Contains(f.FrontMatter, "evomem_project") {
		t.Errorf("the kept header lost text: %q", f.FrontMatter)
	}
}

func replaceLine(s, name, with string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		if strings.HasPrefix(l, name+":") {
			lines[i] = with
		}
	}
	return strings.Join(lines, "\n")
}

func TestAFileNameStaysInsideItsFolder(t *testing.T) {
	n := sample()
	for project, dir := range map[string]string{
		"evomem":       "evomem",
		"Türkçe proje": "Türkçe%20proje",
		"../escape":    "%2E.%2Fescape",
		".hidden":      "%2Ehidden",
		"a/b\\c:d":     "a%2Fb%5Cc%3Ad",
		"100%":         "100%25",
		"..":           "%2E.",
		"ok-name_v1.2": "ok-name_v1.2",
	} {
		n.ProjectID = project
		got := FileName(n)
		want := path.Join(dir, "2026-12-06-"+n.ID+".md")
		if got != want {
			t.Errorf("%q: %q, want %q", project, got, want)
		}
	}
}
