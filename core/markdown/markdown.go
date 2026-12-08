// Package markdown turns notes into Markdown files and back (ADR-0044).
//
// A file evomem wrote carries the note in six `evomem_` properties at the top,
// each value a JSON string, which is also a YAML double-quoted scalar. Every
// other line of a file's header is kept as raw text and never parsed, so no
// YAML parser is needed and a vault's own properties survive the trip.
package markdown

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/forgeprint/evomem/shared/models"
)

// Metadata keys an imported note carries.
const (
	// MetaPath is where a foreign file was, under the imported folder,
	// with forward slashes.
	MetaPath = "markdown_path"
	// MetaFrontMatter is a file's header, minus evomem's own lines, as it
	// was written. It is written back on export.
	MetaFrontMatter = "markdown_front_matter"
)

// ErrNotANote is a file that cannot become a note: empty, or carrying
// evomem's properties in a shape evomem did not write.
var ErrNotANote = errors.New("markdown: not a note")

const (
	keyID        = "evomem_id"
	keyProject   = "evomem_project"
	keySource    = "evomem_source_type"
	keyCreated   = "evomem_created_at"
	keyUpdated   = "evomem_updated_at"
	keyMetadata  = "evomem_metadata"
	keyHash      = "evomem_hash"
	fence        = "---"
	timeEncoding = time.RFC3339Nano
)

var ownKeys = map[string]bool{
	keyID: true, keyProject: true, keySource: true,
	keyCreated: true, keyUpdated: true, keyMetadata: true, keyHash: true,
}

// File is what Decode read.
type File struct {
	// Note has the content and metadata always, and the id, project,
	// source type and times when Ours.
	Note *models.Note
	// Ours is a file evomem exported: it carries evomem_id.
	Ours bool
	// FrontMatter is the header's lines that are not evomem's.
	FrontMatter string
	// Edited is an evomem file whose content, kept header or metadata no
	// longer match the hash export wrote, or that has no hash. Only then
	// does the file's modification time say anything about an edit: a
	// copy or a clone moves the time of a file nobody touched.
	Edited bool
}

// Encode renders a note as the file export writes.
func Encode(n *models.Note) ([]byte, error) {
	raw, _ := n.MetaString(MetaFrontMatter)
	meta := make(map[string]any, len(n.Metadata))
	for k, v := range n.Metadata {
		if k != MetaFrontMatter {
			meta[k] = v
		}
	}
	metaJSON, err := jsonText(meta)
	if err != nil {
		return nil, fmt.Errorf("markdown: note %s: %w", n.ID, err)
	}

	kept := keptHeader(raw)
	var b bytes.Buffer
	b.WriteString(fence + "\n")
	for _, p := range [][2]string{
		{keyID, n.ID},
		{keyProject, n.ProjectID},
		{keySource, string(n.SourceType)},
		{keyCreated, n.CreatedAt.UTC().Format(timeEncoding)},
		{keyUpdated, n.UpdatedAt.UTC().Format(timeEncoding)},
		{keyMetadata, metaJSON},
		{keyHash, hash(strings.TrimSpace(n.Content), kept, metaJSON)},
	} {
		v, err := jsonText(p[1])
		if err != nil {
			return nil, fmt.Errorf("markdown: note %s: %w", n.ID, err)
		}
		b.WriteString(p[0] + ": " + v + "\n")
	}
	if kept != "" {
		b.WriteString(kept + "\n")
	}
	b.WriteString(fence + "\n")
	b.WriteString(n.Content)
	if !strings.HasSuffix(n.Content, "\n") {
		b.WriteByte('\n')
	}
	return b.Bytes(), nil
}

// keptHeader is a note's kept header as export writes it. A line that would
// read back as one of evomem's own, or end the header, becomes a YAML
// comment: still there to read, unable to rename a note.
func keptHeader(raw string) string {
	raw = strings.Trim(raw, "\n")
	if raw == "" {
		return ""
	}
	lines := strings.Split(raw, "\n")
	for i, line := range lines {
		if parsedAsOwn(line) || strings.TrimRight(line, " \t") == fence {
			lines[i] = "# " + line
		}
	}
	return strings.Join(lines, "\n")
}

// hash is what export wrote, over what Decode reads back: the trimmed
// content, the kept header and the metadata as compact JSON with sorted
// keys. Re-quoting a value or turning LF into CRLF is not an edit.
func hash(content, kept, metaJSON string) string {
	sum := sha256.Sum256([]byte(content + "\x00" + kept + "\x00" + metaJSON))
	return hex.EncodeToString(sum[:])
}

// jsonText is v as compact JSON, without escaping <, > and &, which a
// person reading the file would only have to unescape in their head.
func jsonText(v any) (string, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	return strings.TrimSuffix(b.String(), "\n"), nil
}

// Decode reads a file. A file evomem wrote comes back as the note it was;
// any other file comes back as content and its raw header.
func Decode(data []byte) (*File, error) { return decode(data, true) }

// DecodeForeign reads any file as one evomem did not write: every header
// line, evomem's included, is kept as raw text. It is how a folder somebody
// else wrote is read (ADR-0044 §2).
func DecodeForeign(data []byte) (*File, error) { return decode(data, false) }

func parsedAsOwn(line string) bool {
	name, _, ok := strings.Cut(line, ":")
	return ok && ownKeys[name]
}

func decode(data []byte, trust bool) (*File, error) {
	text := strings.TrimPrefix(string(data), "\ufeff")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	header, body, found := splitHeader(text)

	f := &File{Note: &models.Note{}}
	own := map[string]string{}
	if found {
		var rest []string
		for _, line := range header {
			name, value, ok := strings.Cut(line, ":")
			if !trust || !ok || !ownKeys[name] {
				rest = append(rest, line)
				continue
			}
			if _, twice := own[name]; twice {
				return nil, fmt.Errorf("%w: %s appears twice", ErrNotANote, name)
			}
			s, err := scalar(value)
			if err != nil {
				return nil, fmt.Errorf("%w: %s: %v", ErrNotANote, name, err)
			}
			own[name] = s
		}
		f.FrontMatter = strings.Trim(strings.Join(rest, "\n"), "\n")
	}

	n := f.Note
	n.Content = strings.TrimSpace(body)
	if n.Content == "" {
		return nil, fmt.Errorf("%w: there is no text", ErrNotANote)
	}
	if len(own) > 0 {
		if err := fill(n, own); err != nil {
			return nil, err
		}
		f.Ours = true
		meta := make(map[string]any, len(n.Metadata))
		for k, v := range n.Metadata {
			if k != MetaFrontMatter {
				meta[k] = v
			}
		}
		metaJSON, err := jsonText(meta)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrNotANote, err)
		}
		f.Edited = own[keyHash] == "" || own[keyHash] != hash(n.Content, f.FrontMatter, metaJSON)
	}
	if f.FrontMatter != "" {
		n.SetMeta(MetaFrontMatter, f.FrontMatter)
	} else if n.Metadata != nil {
		delete(n.Metadata, MetaFrontMatter)
	}
	return f, nil
}

// scalar reads one of evomem's values. Export writes a JSON string, which is
// a YAML double-quoted scalar; an editor that rewrites the header as YAML
// may leave it single-quoted or plain, so both are read too. Anything that
// spans lines is not one of evomem's values.
func scalar(value string) (string, error) {
	v := strings.TrimSpace(value)
	switch {
	case v == "":
		return "", errors.New("no value on its line")
	case v[0] == '"':
		var s string
		if err := json.Unmarshal([]byte(v), &s); err != nil {
			return "", errors.New("not a quoted string")
		}
		return s, nil
	case v[0] == '\'':
		if len(v) < 2 || v[len(v)-1] != '\'' {
			return "", errors.New("the quote is not closed")
		}
		return strings.ReplaceAll(v[1:len(v)-1], "''", "'"), nil
	default:
		return v, nil
	}
}

// splitHeader finds a header: `---` as the first line, closed by the next
// `---` line. Without both, there is none and the whole text is the body.
func splitHeader(text string) (header []string, body string, found bool) {
	first, rest, ok := strings.Cut(text, "\n")
	if !ok || strings.TrimRight(first, " \t") != fence {
		return nil, text, false
	}
	for {
		line, next, more := strings.Cut(rest, "\n")
		if strings.TrimRight(line, " \t") == fence {
			return header, next, true
		}
		if !more {
			return nil, text, false
		}
		header = append(header, line)
		rest = next
	}
}

func fill(n *models.Note, own map[string]string) error {
	for _, k := range []string{keyID, keyProject, keySource, keyCreated, keyUpdated} {
		if own[k] == "" {
			return fmt.Errorf("%w: %s is missing", ErrNotANote, k)
		}
	}
	if !models.ValidULID(own[keyID]) {
		return fmt.Errorf("%w: %s is not an identifier", ErrNotANote, keyID)
	}
	created, err := time.Parse(timeEncoding, own[keyCreated])
	if err != nil {
		return fmt.Errorf("%w: %s: %v", ErrNotANote, keyCreated, err)
	}
	updated, err := time.Parse(timeEncoding, own[keyUpdated])
	if err != nil {
		return fmt.Errorf("%w: %s: %v", ErrNotANote, keyUpdated, err)
	}
	n.ID, n.ProjectID, n.SourceType = own[keyID], own[keyProject], models.SourceType(own[keySource])
	n.CreatedAt, n.UpdatedAt = created.UTC(), updated.UTC()
	if raw, ok := own[keyMetadata]; ok {
		if err := n.UnmarshalMetadata(raw); err != nil {
			return fmt.Errorf("%w: %s: %v", ErrNotANote, keyMetadata, err)
		}
	}
	if err := n.Validate(); err != nil {
		return fmt.Errorf("%w: %v", ErrNotANote, err)
	}
	return nil
}

// FileName is where export writes a note, under the folder it was given:
// the project's folder, then the day it was made and its id.
func FileName(n *models.Note) string {
	return path.Join(folderName(n.ProjectID), n.CreatedAt.UTC().Format("2006-01-02")+"-"+n.ID+".md")
}

// folderName keeps letters, digits, `-`, `_` and `.` and percent-encodes
// every other byte, and a leading `.`, so a project can name neither a
// path outside the folder nor a hidden one.
func folderName(project string) string {
	var b strings.Builder
	for i, w := 0, 0; i < len(project); i += w {
		r, size := utf8.DecodeRuneInString(project[i:])
		w = size
		keep := r != utf8.RuneError &&
			(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' || (r == '.' && i > 0))
		if keep {
			b.WriteString(project[i : i+size])
			continue
		}
		for _, c := range []byte(project[i : i+size]) {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}
