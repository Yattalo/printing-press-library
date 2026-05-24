// Copyright 2026 yattalo. Licensed under Apache-2.0. See LICENSE.
// Manual tests for the promoted arXiv query command. They use httptest and
// --dry-run so the gate is deterministic and never calls export.arxiv.org.

package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runArxivCmd(t *testing.T, args ...string) (stdout string, stderr string, err error) {
	t.Helper()
	if _, ok := os.LookupEnv("ARXIV_CONFIG"); !ok {
		t.Setenv("ARXIV_CONFIG", filepath.Join(t.TempDir(), "missing-config.toml"))
	}
	var flags rootFlags
	root := newRootCmd(&flags)
	var outBuf, errBuf bytes.Buffer
	root.SetOut(&outBuf)
	root.SetErr(&errBuf)
	root.SetArgs(args)
	err = root.Execute()
	return outBuf.String(), errBuf.String(), err
}

func withFakeArxivTTY(t *testing.T) func() {
	t.Helper()
	prev := isTerminal
	isTerminal = func(io.Writer) bool { return true }
	return func() { isTerminal = prev }
}

func arxivAtomFixture(total, start, perPage int, ids ...string) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<?xml version='1.0'?><feed xmlns="http://www.w3.org/2005/Atom" xmlns:opensearch="http://a9.com/-/spec/opensearch/1.1/"><title>ArXiv Query</title><opensearch:totalResults>%d</opensearch:totalResults><opensearch:startIndex>%d</opensearch:startIndex><opensearch:itemsPerPage>%d</opensearch:itemsPerPage>`, total, start, perPage)
	for _, id := range ids {
		fmt.Fprintf(&b, `<entry><id>http://arxiv.org/abs/%s</id><title>  Paper   %s  </title><summary> Summary for %s. </summary><updated>2026-05-24T00:00:00Z</updated><published>2026-05-23T00:00:00Z</published><author><name>Ada Lovelace</name></author><category term="cs.AI"/></entry>`, id, id, id)
	}
	b.WriteString(`</feed>`)
	return b.String()
}

func newArxivMockServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/query" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/atom+xml")
		if r.URL.Query().Get("search_query") == "fail" || r.URL.Query().Get("id_list") == "fail" {
			http.Error(w, `{"error":"boom"}`, http.StatusBadRequest)
			return
		}
		if r.URL.Query().Get("search_query") == "badxml" {
			_, _ = w.Write([]byte(`<feed xmlns="http://www.w3.org/2005/Atom"><entry>`))
			return
		}
		if r.URL.Query().Get("search_query") == "jsonarray" {
			_, _ = w.Write([]byte(`[{"id":"json-1","title":"JSON Paper"},{"id":"json-2","title":"Second JSON Paper"}]`))
			return
		}
		start := r.URL.Query().Get("start")
		if start == "1" {
			_, _ = w.Write([]byte(arxivAtomFixture(2, 1, 1, "1706.03763")))
			return
		}
		_, _ = w.Write([]byte(arxivAtomFixture(2, 0, 1, "1706.03762")))
	}))
}

func TestQueryPromoted_ParentRegistersCommand(t *testing.T) {
	var flags rootFlags
	root := newRootCmd(&flags)
	cmd, _, err := root.Find([]string{"query"})
	if err != nil || cmd == nil || cmd.Name() != "query" {
		t.Fatalf("root.Find(query) = cmd=%v err=%v", cmd, err)
	}
}

func TestQueryPromoted_RequiresSearchOrID(t *testing.T) {
	if _, _, err := runArxivCmd(t, "query"); err == nil || !strings.Contains(err.Error(), "either --search-query or --id-list is required") {
		t.Fatalf("query without selector err = %v", err)
	}
}

func TestQueryPromoted_DryRunBuildsRequest(t *testing.T) {
	stdout, _, err := runArxivCmd(
		t,
		"query",
		"--agent",
		"--dry-run",
		"--search-query", "cat:cs.AI",
		"--start", "2",
		"--max-results", "3",
		"--sort-by", "submittedDate",
		"--sort-order", "descending",
	)
	if err != nil {
		t.Fatalf("query dry-run: %v", err)
	}
	for _, want := range []string{`"dry_run": true`, `"source": "live"`} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("query dry-run stdout missing %s: %s", want, stdout)
		}
	}
}

func TestQueryPromoted_AllowedSetWarningsDoNotFail(t *testing.T) {
	stdout, _, err := runArxivCmd(
		t,
		"query",
		"--agent",
		"--dry-run",
		"--search-query", "cat:cs.AI",
		"--sort-by", "weird",
		"--sort-order", "sideways",
	)
	if err != nil {
		t.Fatalf("query invalid allowed-set warning dry-run should not fail: %v", err)
	}
	if !strings.Contains(stdout, `"dry_run": true`) {
		t.Fatalf("query warning stdout = %s", stdout)
	}
}

func TestQueryPromoted_LiveMockParsesAtomAndFormatsOutputs(t *testing.T) {
	srv := newArxivMockServer(t)
	defer srv.Close()
	t.Setenv("ARXIV_BASE_URL", srv.URL)
	stdout, _, err := runArxivCmd(t, "query", "--json", "--data-source", "live", "--no-cache", "--search-query", "cat:cs.AI", "--max-results", "1", "--select", "entries.id,total_results")
	if err != nil {
		t.Fatalf("query json live: %v", err)
	}
	if !strings.Contains(stdout, "1706.03762") || !strings.Contains(stdout, `"meta"`) {
		t.Fatalf("query json stdout = %s", stdout)
	}

	stdout, _, err = runArxivCmd(t, "query", "--csv", "--data-source", "live", "--no-cache", "--id-list", "1706.03762")
	if err != nil {
		t.Fatalf("query csv live: %v", err)
	}
	if !strings.Contains(stdout, "entries") && !strings.Contains(stdout, "total_results") {
		t.Fatalf("query csv stdout = %s", stdout)
	}

	restore := withFakeArxivTTY(t)
	stdout, _, err = runArxivCmd(t, "query", "--data-source", "live", "--no-cache", "--search-query", "jsonarray")
	restore()
	if err != nil {
		t.Fatalf("query tty live: %v", err)
	}
	if !strings.Contains(stdout, "json-1") {
		t.Fatalf("query tty stdout = %s", stdout)
	}
}

func TestQueryPromoted_LiveMockAllPagesAndErrors(t *testing.T) {
	srv := newArxivMockServer(t)
	defer srv.Close()
	t.Setenv("ARXIV_BASE_URL", srv.URL)
	stdout, _, err := runArxivCmd(t, "query", "--json", "--data-source", "live", "--no-cache", "--search-query", "cat:cs.AI", "--max-results", "1", "--all")
	if err != nil {
		t.Fatalf("query all-pages live: %v", err)
	}
	if !strings.Contains(stdout, "1706.03762") || !strings.Contains(stdout, "1706.03763") {
		t.Fatalf("query all-pages stdout = %s", stdout)
	}
	if _, _, err = runArxivCmd(t, "query", "--data-source", "live", "--no-cache", "--search-query", "fail"); err == nil {
		t.Fatal("query API error: got nil")
	}
	stdout, _, err = runArxivCmd(t, "query", "--json", "--data-source", "live", "--no-cache", "--search-query", "badxml")
	if err != nil {
		t.Fatalf("query bad XML is passed through as raw output, got err: %v", err)
	}
	if !strings.Contains(stdout, `\u003cfeed`) && !strings.Contains(stdout, `<feed`) {
		t.Fatalf("query bad XML stdout = %s", stdout)
	}
}

func TestQueryPromoted_ConfigParseError(t *testing.T) {
	badConfig := filepath.Join(t.TempDir(), "bad.toml")
	if err := os.WriteFile(badConfig, []byte("base_url = [\n"), 0o600); err != nil {
		t.Fatalf("write bad config: %v", err)
	}
	if _, _, err := runArxivCmd(t, "query", "--config", badConfig, "--dry-run", "--search-query", "cat:cs.AI"); err == nil || !strings.Contains(err.Error(), "parsing config") {
		t.Fatalf("query bad config err = %v", err)
	}
}

func TestQueryPromoted_FilteredEnvelopeRemainsJSON(t *testing.T) {
	raw := json.RawMessage(`{"entries":[{"id":"x","title":"Title","summary":"Long"}],"total_results":1}`)
	filtered := filterFields(raw, "entries.id,total_results")
	wrapped, err := wrapWithProvenance(filtered, DataProvenance{Source: "live"})
	if err != nil {
		t.Fatal(err)
	}
	if !json.Valid(wrapped) || !strings.Contains(string(wrapped), `"total_results":1`) {
		t.Fatalf("wrapped filtered envelope = %s", wrapped)
	}
}
