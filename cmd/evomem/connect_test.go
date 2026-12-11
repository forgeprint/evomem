package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

// A GitHub connection names no address unless it is an Enterprise host; the
// row still records the one it pulls from (ADR-0047).
func TestConnectGitHubDefaultsToItsAPI(t *testing.T) {
	withStore(t)
	t.Setenv("EVOMEM_SECRET_KEY", strings.Repeat("evomem-test-key-", 2))
	var out bytes.Buffer
	if err := run([]string{"connect", "-add", "github", "-project", "evomem", "-query", "forgeprint/evomem"},
		&out, strings.NewReader("gh-token\n")); err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}

	db, err := openStore()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	conns, err := db.Connections(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(conns) != 1 || conns[0].SourceType != "github" || conns[0].BaseURL != "https://api.github.com" {
		t.Fatalf("connections %+v", conns)
	}
}
