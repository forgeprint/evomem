package main

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// A log written to a file is bounded: past its size it moves aside to .1,
// replacing the one before, and a fresh file starts (ADR-0048).
func TestLogFileRotatesPastItsSize(t *testing.T) {
	path := filepath.Join(t.TempDir(), "access.log")
	f, err := openLogFile(path, 100)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	line := strings.Repeat("a", 39) + "\n"
	for i := 0; i < 2; i++ {
		if _, err := f.Write([]byte(line)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(path + ".1"); !os.IsNotExist(err) {
		t.Fatalf("rotated before the limit: %v", err)
	}

	if _, err := f.Write([]byte("b" + line[1:])); err != nil {
		t.Fatal(err)
	}
	old, _ := os.ReadFile(path + ".1")
	cur, _ := os.ReadFile(path)
	if string(old) != line+line || string(cur) != "b"+line[1:] {
		t.Fatalf("old %q, current %q", old, cur)
	}

	for i := 0; i < 3; i++ {
		f.Write([]byte(line))
	}
	old, _ = os.ReadFile(path + ".1")
	if strings.Count(string(old), "\n") != 2 || !strings.HasPrefix(string(old), "b") {
		t.Fatalf("the second rotation kept %q, want the file before it", old)
	}
	if _, err := os.Stat(path + ".2"); !os.IsNotExist(err) {
		t.Fatal("kept more than one old file")
	}
}

// An existing file counts towards the limit: a restart must not start the
// count from zero.
func TestLogFileCountsWhatIsAlreadyThere(t *testing.T) {
	path := filepath.Join(t.TempDir(), "access.log")
	if err := os.WriteFile(path, []byte(strings.Repeat("x", 90)), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := openLogFile(path, 100)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	f.Write([]byte("0123456789abcdef\n"))
	if _, err := os.Stat(path + ".1"); err != nil {
		t.Fatalf("did not rotate a file that was already near its size: %v", err)
	}
}

// The server writes from every request at once.
func TestLogFileTakesConcurrentWrites(t *testing.T) {
	path := filepath.Join(t.TempDir(), "access.log")
	f, err := openLogFile(path, 1000)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			f.Write([]byte("0123456789012345678\n"))
		}()
	}
	wg.Wait()
	a, _ := os.ReadFile(path)
	b, _ := os.ReadFile(path + ".1")
	if got := strings.Count(string(a)+string(b), "\n"); got != 50 {
		t.Fatalf("%d lines survived, want 50", got)
	}
}

func TestAccessLogChoosesWhereItGoes(t *testing.T) {
	t.Setenv("EVOMEM_ACCESS_LOG", "off")
	if w, err := accessLog(); w != nil || err != nil {
		t.Fatalf("off: %v %v", w, err)
	}
	t.Setenv("EVOMEM_ACCESS_LOG", "")
	if w, err := accessLog(); w != os.Stderr || err != nil {
		t.Fatalf("unset: %v %v", w, err)
	}
	path := filepath.Join(t.TempDir(), "access.log")
	t.Setenv("EVOMEM_ACCESS_LOG", path)
	w, err := accessLog()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := w.(*logFile); !ok {
		t.Fatalf("a path gave %T", w)
	}
	w.(*logFile).Close()
}
