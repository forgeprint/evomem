package main

import (
	"bufio"
	"io"
	"net/http"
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
		t.Skip("run by TestServeAnswersMCPAndStopsCleanlyOnSIGTERM")
	}
	if err := run([]string{"serve", "-addr", os.Getenv("EVOMEM_SERVE_CHILD_ADDR")}, os.Stdout, nil); err != nil {
		os.Stderr.WriteString(err.Error() + "\n")
		os.Exit(1)
	}
	os.Exit(0)
}

// waitForListening reads the child's stdout until it names the address it is
// serving on, and keeps draining it after so the child never blocks.
func waitForListening(t *testing.T, stdout io.Reader, stderr *strings.Builder) string {
	t.Helper()
	listening := make(chan string, 1)
	go func() {
		lines := bufio.NewScanner(stdout)
		for lines.Scan() {
			if addr, ok := strings.CutPrefix(lines.Text(), "serving on "); ok {
				listening <- addr
				break
			}
		}
		for lines.Scan() {
		}
		listening <- ""
	}()
	select {
	case addr := <-listening:
		if addr == "" {
			t.Fatalf("the server never said it was listening: %s", stderr.String())
		}
		if strings.HasSuffix(addr, ":0") {
			t.Fatalf("the server named %s, the address it was asked for, not the one it listens on", addr)
		}
		return addr
	case <-time.After(10 * time.Second):
		t.Fatal("the server did not start within ten seconds")
	}
	return ""
}

// serveChild starts a real `evomem serve` in a child process with a store of
// its own, and returns the address it listens on.
func serveChild(t *testing.T, env ...string) (*osexec.Cmd, string, *strings.Builder) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("there is no SIGTERM to send on windows")
	}

	// Port 0: the server names the address only once it is listening on
	// it, so the line carries the port the kernel chose, and a request
	// sent the moment it is read is answered.
	childAddr := "127.0.0.1:0"

	cmd := osexec.Command(os.Args[0], "-test.run=^TestServeChild$")
	cmd.Env = append(os.Environ(),
		"EVOMEM_SERVE_CHILD=1",
		"EVOMEM_SERVE_CHILD_ADDR="+childAddr,
		"EVOMEM_DB="+filepath.Join(t.TempDir(), "evomem.db"),
		"EVOMEM_STORE_DSN=",
		"EVOMEM_API_TOKEN=serve-test-token",
		"EVOMEM_ADDR=",
		"EVOMEM_ACCESS_LOG=off",
		"EVOMEM_EMBEDDING_URL=",
	)
	cmd.Env = append(cmd.Env, env...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	stderr := &strings.Builder{}
	cmd.Stderr = stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill() })

	return cmd, waitForListening(t, stdout, stderr), stderr
}

// stopsCleanly sends SIGTERM and waits for a clean exit.
func stopsCleanly(t *testing.T, cmd *osexec.Cmd, stderr *strings.Builder) {
	t.Helper()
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

// docker stop and systemd send SIGTERM. Without a handler the process dies
// where it stands: requests in flight are cut and the store is not closed.
func TestServeAnswersMCPAndStopsCleanlyOnSIGTERM(t *testing.T) {
	cmd, addr, stderr := serveChild(t)

	// The MCP endpoint is wired to the store the server opened.
	mcp := `{"jsonrpc":"2.0","id":1,"method":"server/discover","params":{"_meta":{` +
		`"io.modelcontextprotocol/protocolVersion":"2026-07-28",` +
		`"io.modelcontextprotocol/clientCapabilities":{}}}}`
	req, _ := http.NewRequest(http.MethodPost, "http://"+addr+"/mcp", strings.NewReader(mcp))
	req.Header.Set("Authorization", "Bearer serve-test-token")
	req.Header.Set("MCP-Protocol-Version", "2026-07-28")
	req.Header.Set("Mcp-Method", "server/discover")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	answer, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(answer), `"supportedVersions"`) {
		t.Errorf("POST /mcp: %d %s", resp.StatusCode, answer)
	}

	stopsCleanly(t, cmd, stderr)
}

// With a model configured, what is written is embedded in the background and
// found by meaning, and the worker stops with the server.
func TestServeEmbedsWhatIsWrittenAndStillStopsCleanly(t *testing.T) {
	cmd, addr, stderr := serveChild(t, "EVOMEM_EMBEDDING_URL="+fakeEmbedder(t))

	req, _ := http.NewRequest(http.MethodPost, "http://"+addr+"/ingest",
		strings.NewReader(`{"content":"veritabanı kilitlendi","project":"evomem"}`))
	req.Header.Set("Authorization", "Bearer serve-test-token")
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		t.Fatalf("POST /ingest: %d", resp.StatusCode)
	}

	// No word in common: only a vector finds it.
	deadline := time.Now().Add(10 * time.Second)
	for {
		req, _ := http.NewRequest(http.MethodGet,
			"http://"+addr+"/notes?q=the+database+froze", nil)
		req.Header.Set("Authorization", "Bearer serve-test-token")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if strings.Contains(string(body), "veritabanı kilitlendi") {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("not found by meaning within ten seconds: %s (%s)", body, stderr.String())
		}
		time.Sleep(50 * time.Millisecond)
	}

	stopsCleanly(t, cmd, stderr)
}
