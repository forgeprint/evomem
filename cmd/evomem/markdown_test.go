package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExportThenImportIntoAnotherStore(t *testing.T) {
	withStore(t)
	exec(t, "", "add", "-project", "evomem", "veritabanı kilitlendi")
	exec(t, "", "add", "-project", "pendra", "kahve aldım")
	dir := t.TempDir()

	if got := exec(t, "", "export", dir); !strings.Contains(got, "2 notes written to "+dir) {
		t.Fatalf("export said %q", got)
	}
	if got := exec(t, "", "export", "-project", "evomem", dir); !strings.Contains(got, "1 note written") {
		t.Fatalf("export of one project said %q", got)
	}

	withStore(t)
	got := exec(t, "", "import", dir)
	if !strings.Contains(got, "2 added") {
		t.Fatalf("import said %q", got)
	}
	if got := exec(t, "", "import", dir); !strings.Contains(got, "2 unchanged") {
		t.Fatalf("a second import said %q", got)
	}
	if list := exec(t, "", "list", "-project", "pendra"); !strings.Contains(list, "kahve aldım") {
		t.Errorf("the note did not come back into its project:\n%s", list)
	}
}

func TestImportFilesForeignNotesUnderTheProject(t *testing.T) {
	withStore(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.md"), []byte("---\ntags: [x]\n---\nbir not\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "empty.md"), []byte("\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("EVOMEM_PROJECT", "")
	got := exec(t, "", "import", dir)
	if !strings.Contains(got, "skipped a.md") || !strings.Contains(got, "-project") {
		t.Errorf("with no project it said %q", got)
	}

	t.Setenv("EVOMEM_PROJECT", "kasa")
	got = exec(t, "", "import", dir)
	if !strings.Contains(got, "1 added") || !strings.Contains(got, "skipped empty.md") {
		t.Errorf("import said %q", got)
	}
	if got := exec(t, "", "import", "-project", "kasa", dir); !strings.Contains(got, "1 already here") {
		t.Errorf("a second import said %q", got)
	}
	if list := exec(t, "", "list", "-project", "kasa"); !strings.Contains(list, "bir not") || !strings.Contains(list, "markdown") {
		t.Errorf("list:\n%s", list)
	}
}

func TestImportAndExportNeedAFolder(t *testing.T) {
	withStore(t)
	for _, cmd := range []string{"import", "export"} {
		var out bytes.Buffer
		if err := run([]string{cmd}, &out, strings.NewReader("")); err == nil {
			t.Errorf("%s with no folder did not fail", cmd)
		}
	}
}

func TestImportPassesTaintedThrough(t *testing.T) {
	withStore(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.md"), []byte("birinin notu\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	exec(t, "", "import", "-project", "theirs", "-tainted", dir)
	if list := exec(t, "", "list", "-project", "theirs"); !strings.Contains(list, `"tainted": true`) {
		t.Errorf("-tainted did not mark the note:\n%s", list)
	}
}
