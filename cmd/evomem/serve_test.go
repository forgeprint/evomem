package main

import (
	"bufio"
	"os"
	osexec "os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestServeChild is not a test on its own: it is the process the next test
// starts, so that a real signal reaches a real `evomem serve`.
func TestServeChild(t *testing.T) {
	if os.Getenv("EVOMEM_SERVE_CHILD") != "1" {
		t.Skip("run by TestServeStopsCleanlyOnSIGTERM")
	}
	if err := run([]string{"serve", "-addr", "127.0.0.1:0"}, os.Stdout, nil); err != nil {
		os.Stderr.WriteString(err.Error() + "\n")
		os.Exit(1)
	}
	os.Exit(0)
}

// docker stop and systemd send SIGTERM. Without a handler the process dies
// where it stands: requests in flight are cut and the store is not closed.
func TestServeStopsCleanlyOnSIGTERM(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("there is no SIGTERM to send on windows")
	}

	cmd := osexec.Command(os.Args[0], "-test.run=^TestServeChild$")
	cmd.Env = append(os.Environ(),
		"EVOMEM_SERVE_CHILD=1",
		"EVOMEM_DB="+filepath.Join(t.TempDir(), "evomem.db"),
		"EVOMEM_STORE_DSN=",
		"EVOMEM_API_TOKEN=serve-test-token",
		"EVOMEM_ADDR=",
		"EVOMEM_ACCESS_LOG=off",
	)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill() })

	listening := make(chan bool, 1)
	go func() {
		lines := bufio.NewScanner(stdout)
		for lines.Scan() {
			if strings.HasPrefix(lines.Text(), "serving on ") {
				listening <- true
				break
			}
		}
		for lines.Scan() {
		}
		listening <- false
	}()
	select {
	case ok := <-listening:
		if !ok {
			t.Fatalf("the server never said it was listening: %s", stderr.String())
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the server did not start within ten seconds")
	}

	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("after SIGTERM: %v, want a clean exit (%s)", err, stderr.String())
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the server did not stop within ten seconds of SIGTERM")
	}
}
