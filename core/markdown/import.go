package markdown

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/forgeprint/evomem/shared/database"
	"github.com/forgeprint/evomem/shared/models"
)

// maxFileBytes is the largest file import reads. A chosen number, not a
// measured one (ADR-0044).
const maxFileBytes = 4 << 20

// Store is what import and export need from the database.
type Store interface {
	Get(ctx context.Context, id string) (*models.Note, error)
	Absorb(ctx context.Context, n *models.Note) (bool, error)
	Create(ctx context.Context, n *models.Note) error
	Update(ctx context.Context, n *models.Note) error
	Deleted(ctx context.Context, id string) (bool, error)
	List(ctx context.Context, opts database.ListOptions) ([]*models.Note, error)
}

// Options are an import's choices.
type Options struct {
	// ProjectID is where a foreign file goes. evomem's own files keep the
	// project they name.
	ProjectID string
	// Tainted marks every note the run writes as somebody else's words,
	// and trusts no file's evomem_ lines: every file is foreign.
	Tainted bool
}

// Result is what an import did, file by file.
type Result struct {
	Added      int
	Updated    int
	Unchanged  int
	Duplicates int
	Skipped    []Skip
}

// Skip is a file that was not imported, and why.
type Skip struct {
	Path   string
	Reason string
}

// Import reads every Markdown file under root (ADR-0044 §2).
func Import(ctx context.Context, store Store, root string, opts Options) (Result, error) {
	var r Result
	// The folder the user named, even when it is a link to one: WalkDir
	// does not go into a root that is a link.
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		return r, err
	}
	info, err := os.Stat(root)
	if err != nil {
		return r, err
	}
	if !info.IsDir() {
		return r, fmt.Errorf("markdown: %s is not a folder", root)
	}

	seen := map[string]map[string]bool{}
	contents := func(project string) (map[string]bool, error) {
		if set, ok := seen[project]; ok {
			return set, nil
		}
		set := map[string]bool{}
		for offset := 0; ; offset += 1000 {
			notes, err := store.List(ctx, database.ListOptions{ProjectID: project, Limit: 1000, Offset: offset})
			if err != nil {
				return nil, err
			}
			for _, n := range notes {
				set[strings.TrimSpace(n.Content)] = true
			}
			if len(notes) < 1000 {
				break
			}
		}
		seen[project] = set
		return set, nil
	}

	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == root {
			return nil
		}
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || !isMarkdown(d.Name()) || strings.HasPrefix(d.Name(), ".") {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		skip := func(reason string) { r.Skipped = append(r.Skipped, Skip{Path: rel, Reason: reason}) }

		data, info, err := readFile(p)
		if err != nil {
			skip(err.Error())
			return nil
		}
		decode := Decode
		if opts.Tainted {
			decode = DecodeForeign
		}
		f, err := decode(data)
		if err != nil {
			skip(strings.TrimPrefix(err.Error(), "markdown: "))
			return nil
		}
		n := f.Note
		if f.Ours {
			modified := time.Time{}
			if f.Edited {
				modified = info.ModTime()
			}
			reason, err := importOwn(ctx, store, n, modified, &r)
			if reason != "" {
				skip(reason)
			}
			return err
		}
		if opts.Tainted {
			n.MarkTainted(string(models.SourceMarkdown))
		}

		if opts.ProjectID == "" {
			skip("no project to file it under: pass -project")
			return nil
		}
		set, err := contents(opts.ProjectID)
		if err != nil {
			return err
		}
		if set[n.Content] {
			r.Duplicates++
			return nil
		}
		n.ProjectID = opts.ProjectID
		n.SourceType = models.SourceMarkdown
		// Made when the file was; written here now. Sync pushes by
		// updated_at and archiving trusts it, so a write dated in the
		// past would never reach the mirror (ADR-0044 §2).
		n.CreatedAt = info.ModTime().UTC()
		n.UpdatedAt = time.Now().UTC()
		n.SetMeta(MetaPath, rel)
		if err := store.Create(ctx, n); err != nil {
			return err
		}
		set[n.Content] = true
		r.Added++
		return nil
	})
	return r, err
}

func isMarkdown(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	return ext == ".md" || ext == ".markdown"
}

// readFile reads at most maxFileBytes, and says so when there is more.
func readFile(p string) ([]byte, os.FileInfo, error) {
	fh, err := os.Open(p)
	if err != nil {
		return nil, nil, err
	}
	defer fh.Close()
	info, err := fh.Stat()
	if err != nil {
		return nil, nil, err
	}
	data, err := io.ReadAll(io.LimitReader(fh, maxFileBytes+1))
	if err != nil {
		return nil, nil, err
	}
	if len(data) > maxFileBytes {
		return nil, nil, fmt.Errorf("larger than %d MiB", maxFileBytes>>20)
	}
	if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
		return nil, nil, errors.New("not UTF-8 text")
	}
	return data, info, nil
}

// importOwn brings a file evomem exported back to its note (ADR-0044 §2).
// A reason is a file that was skipped.
//
// What is written is dated now, whatever the file says: the write happens
// here, and sync pushes by updated_at. The file's own time only decides
// whether it is newer than the note here: the later of evomem_updated_at
// and, for a file edited since export, its modification time. modified is
// zero for a file that is as export wrote it.
func importOwn(ctx context.Context, store Store, n *models.Note, modified time.Time, r *Result) (string, error) {
	here, err := store.Get(ctx, n.ID)
	switch {
	case errors.Is(err, database.ErrNotFound):
		// The tombstone only for a note that is not here: one can be
		// back despite it, after a restore.
		deleted, err := store.Deleted(ctx, n.ID)
		if err != nil {
			return "", err
		}
		if deleted {
			return "deleted here; remove its evomem_id line to import it as a new note", nil
		}
		n.UpdatedAt = time.Now().UTC()
		if _, err := store.Absorb(ctx, n); err != nil {
			return "", err
		}
		r.Added++
		return "", nil
	case err != nil:
		return "", err
	}

	version := n.UpdatedAt
	if modified.After(version) {
		version = modified
	}
	if sameVersion(here, n) || !version.After(here.UpdatedAt) {
		r.Unchanged++
		return "", nil
	}
	here.Content, here.Metadata = n.Content, n.Metadata
	if err := store.Update(ctx, here); err != nil {
		return "", err
	}
	r.Updated++
	return "", nil
}

// sameVersion is whether a file says nothing the note here does not.
func sameVersion(here, file *models.Note) bool {
	return strings.TrimSpace(here.Content) == file.Content && reflect.DeepEqual(here.Metadata, file.Metadata)
}

// Export writes every note, or one project's, under root, and returns how
// many files it wrote. It deletes nothing (ADR-0044 §1).
func Export(ctx context.Context, store Store, root, projectID string) (int, error) {
	written := 0
	for offset := 0; ; offset += 1000 {
		notes, err := store.List(ctx, database.ListOptions{ProjectID: projectID, Limit: 1000, Offset: offset})
		if err != nil {
			return written, err
		}
		for _, n := range notes {
			if err := exportOne(root, n); err != nil {
				return written, err
			}
			written++
		}
		if len(notes) < 1000 {
			return written, nil
		}
	}
}

func exportOne(root string, n *models.Note) error {
	data, err := Encode(n)
	if err != nil {
		return err
	}
	p := filepath.Join(root, filepath.FromSlash(FileName(n)))
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(p, data, 0o600); err != nil {
		return err
	}
	// WriteFile keeps the mode of a file that is already there.
	if err := os.Chmod(p, 0o600); err != nil {
		return err
	}
	return os.Chtimes(p, n.UpdatedAt, n.UpdatedAt)
}
