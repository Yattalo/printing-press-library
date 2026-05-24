// Copyright 2026 yattalo. Licensed under Apache-2.0. See LICENSE.
// Manual tests for OpenAlex promoted commands. They keep the gate deterministic
// with httptest and --dry-run, never the public api.openalex.org service.

package cli

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runOpenAlexCmd(t *testing.T, args ...string) (stdout string, stderr string, err error) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	if _, ok := os.LookupEnv("OPENALEX_CONFIG"); !ok {
		t.Setenv("OPENALEX_CONFIG", filepath.Join(t.TempDir(), "missing-config.toml"))
	}
	noColor = false
	humanFriendly = false
	var flags rootFlags
	root := newRootCmd(&flags)
	var outBuf, errBuf bytes.Buffer
	root.SetOut(&outBuf)
	root.SetErr(&errBuf)
	root.SetArgs(args)
	err = root.Execute()
	return outBuf.String(), errBuf.String(), err
}

func withFakeOpenAlexTTY(t *testing.T) func() {
	t.Helper()
	prev := isTerminal
	isTerminal = func(io.Writer) bool { return true }
	return func() { isTerminal = prev }
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, io.ErrClosedPipe
}

func openAlexArrayFixture(label string, n int) string {
	var b strings.Builder
	b.WriteByte('[')
	for i := 0; i < n; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `{"id":"%s-%02d","display_name":"%s %02d","works_count":%d,"cited_by_count":%d}`,
			label, i+1, label, i+1, 100+i, 10+i)
	}
	b.WriteByte(']')
	return b.String()
}

func newOpenAlexMockServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("search") == "fail" || r.URL.Query().Get("q") == "fail" || r.URL.Query().Get("title") == "fail" {
			http.Error(w, `{"error":"boom"}`, http.StatusBadRequest)
			return
		}
		if r.URL.Query().Get("q") == "malformed" || r.URL.Query().Get("title") == "malformed" {
			_, _ = w.Write([]byte(`{`))
			return
		}
		if r.URL.Query().Get("q") == "object" || r.URL.Query().Get("search") == "object" || r.URL.Query().Get("title") == "object" {
			fmt.Fprintf(w, `{"id":"%s-object","display_name":"%s object","requests_remaining":99999}`, strings.Trim(r.URL.Path, "/"), strings.Trim(r.URL.Path, "/"))
			return
		}
		if r.URL.Query().Get("q") == "envelope" {
			_, _ = w.Write([]byte(`{"status":"success","data":[{"id":"wrapped-1","display_name":"Wrapped Work"}]}`))
			return
		}
		switch r.URL.Path {
		case "/autocomplete/works":
			_, _ = w.Write([]byte(openAlexArrayFixture("autocomplete", 26)))
		case "/rate-limit":
			_, _ = w.Write([]byte(`{"requests_per_day":100000,"requests_remaining":99999}`))
		case "/institution-types":
			_, _ = w.Write([]byte(openAlexArrayFixture("institution-types", 26)))
		case "/licenses":
			_, _ = w.Write([]byte(openAlexArrayFixture("licenses", 26)))
		case "/source-types":
			_, _ = w.Write([]byte(openAlexArrayFixture("source-types", 26)))
		case "/text/topics":
			_, _ = w.Write([]byte(openAlexArrayFixture("topics", 26)))
		case "/work-types":
			_, _ = w.Write([]byte(openAlexArrayFixture("work-types", 26)))
		default:
			http.NotFound(w, r)
		}
	}))
}

func newOpenAlexStaticServer(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path != "/rate-limit" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
}

func TestOpenAlexPromoted_ParentRegistersCommands(t *testing.T) {
	var flags rootFlags
	root := newRootCmd(&flags)
	for _, name := range []string{"autocomplete", "institution-types", "licenses", "rate-limit", "source-types", "text", "work-types"} {
		if cmd, _, err := root.Find([]string{name}); err != nil || cmd == nil || cmd.Name() != name {
			t.Fatalf("root.Find(%q) = cmd=%v err=%v", name, cmd, err)
		}
	}
}

func TestAutocompletePromoted_RequiresQ(t *testing.T) {
	if _, _, err := runOpenAlexCmd(t, "autocomplete"); err == nil || !strings.Contains(err.Error(), `required flag "q" not set`) {
		t.Fatalf("autocomplete without q err = %v", err)
	}
}

func TestAutocompletePromoted_DryRunBuildsRequest(t *testing.T) {
	stdout, _, err := runOpenAlexCmd(
		t,
		"autocomplete",
		"--agent",
		"--dry-run",
		"--data-source", "live",
		"--q", "graphene",
		"--entity-type", "works",
		"--filter", "type:journal-article",
	)
	if err != nil {
		t.Fatalf("autocomplete dry-run: %v", err)
	}
	for _, want := range []string{`"dry_run": true`, `"source": "live"`} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("autocomplete dry-run stdout missing %s: %s", want, stdout)
		}
	}
}

func TestAutocompletePromoted_AllowedSetWarningDoesNotFail(t *testing.T) {
	stdout, _, err := runOpenAlexCmd(t, "autocomplete", "--agent", "--dry-run", "--data-source", "live", "--q", "graphene", "--entity-type", "odd")
	if err != nil {
		t.Fatalf("autocomplete invalid allowed-set warning dry-run should not fail: %v", err)
	}
	if !strings.Contains(stdout, `"dry_run": true`) {
		t.Fatalf("autocomplete warning stdout = %s", stdout)
	}
}

func TestAutocompletePromoted_LiveMockOutputsAndErrors(t *testing.T) {
	srv := newOpenAlexMockServer(t)
	defer srv.Close()
	t.Setenv("OPENALEX_BASE_URL", srv.URL)
	stdout, _, err := runOpenAlexCmd(t, "autocomplete", "--json", "--data-source", "live", "--no-cache", "--q", "graphene", "--select", "id,display_name")
	if err != nil {
		t.Fatalf("autocomplete json live: %v", err)
	}
	if !strings.Contains(stdout, "autocomplete-01") || !strings.Contains(stdout, `"meta"`) {
		t.Fatalf("autocomplete json stdout = %s", stdout)
	}

	stdout, _, err = runOpenAlexCmd(t, "autocomplete", "--agent", "--data-source", "live", "--no-cache", "--q", "graphene")
	if err != nil {
		t.Fatalf("autocomplete compact live: %v", err)
	}
	if !strings.Contains(stdout, `"meta"`) {
		t.Fatalf("autocomplete compact stdout = %s", stdout)
	}

	restore := withFakeOpenAlexTTY(t)
	stdout, _, err = runOpenAlexCmd(t, "autocomplete", "--data-source", "live", "--no-cache", "--q", "graphene")
	restore()
	if err != nil {
		t.Fatalf("autocomplete table live: %v", err)
	}
	if !strings.Contains(stdout, "autocomplete 01") {
		t.Fatalf("autocomplete table stdout = %s", stdout)
	}

	stdout, _, err = runOpenAlexCmd(t, "autocomplete", "--plain", "--data-source", "live", "--no-cache", "--q", "object")
	if err != nil {
		t.Fatalf("autocomplete plain object live: %v", err)
	}
	if !strings.Contains(stdout, "autocomplete/works-object") {
		t.Fatalf("autocomplete plain stdout = %s", stdout)
	}

	stdout, _, err = runOpenAlexCmd(t, "autocomplete", "--json", "--data-source", "live", "--no-cache", "--q", "envelope")
	if err != nil {
		t.Fatalf("autocomplete envelope live: %v", err)
	}
	if !strings.Contains(stdout, "Wrapped Work") {
		t.Fatalf("autocomplete envelope stdout = %s", stdout)
	}

	if _, _, err = runOpenAlexCmd(t, "autocomplete", "--data-source", "live", "--no-cache", "--q", "fail"); err == nil {
		t.Fatalf("autocomplete API error: got nil")
	}
	if _, _, err = runOpenAlexCmd(t, "autocomplete", "--json", "--data-source", "live", "--no-cache", "--q", "malformed"); err != nil {
		t.Fatalf("autocomplete malformed JSON is wrapped as string, got err: %v", err)
	}
}

func TestRateLimitPromoted_DryRunAndLiveBranches(t *testing.T) {
	stdout, _, err := runOpenAlexCmd(t, "rate-limit", "--agent", "--dry-run", "--data-source", "live")
	if err != nil {
		t.Fatalf("rate-limit dry-run: %v", err)
	}
	if !strings.Contains(stdout, `"dry_run": true`) {
		t.Fatalf("rate-limit dry-run stdout = %s", stdout)
	}

	srv := newOpenAlexMockServer(t)
	defer srv.Close()
	t.Setenv("OPENALEX_BASE_URL", srv.URL)

	stdout, _, err = runOpenAlexCmd(t, "rate-limit", "--json", "--data-source", "live", "--no-cache", "--select", "requests_remaining")
	if err != nil {
		t.Fatalf("rate-limit json live: %v", err)
	}
	if !strings.Contains(stdout, "99999") || !strings.Contains(stdout, `"meta"`) {
		t.Fatalf("rate-limit json stdout = %s", stdout)
	}

	stdout, _, err = runOpenAlexCmd(t, "rate-limit", "--agent", "--data-source", "live", "--no-cache")
	if err != nil {
		t.Fatalf("rate-limit compact live: %v", err)
	}
	if !strings.Contains(stdout, `"meta"`) {
		t.Fatalf("rate-limit compact stdout = %s", stdout)
	}

	stdout, _, err = runOpenAlexCmd(t, "rate-limit", "--plain", "--data-source", "live", "--no-cache")
	if err != nil {
		t.Fatalf("rate-limit plain live: %v", err)
	}
	if !strings.Contains(stdout, "requests_remaining") {
		t.Fatalf("rate-limit plain stdout = %s", stdout)
	}

	tableSrv := newOpenAlexStaticServer(t, http.StatusOK, openAlexArrayFixture("rate-limit", 26))
	defer tableSrv.Close()
	t.Setenv("OPENALEX_BASE_URL", tableSrv.URL)
	restore := withFakeOpenAlexTTY(t)
	stdout, _, err = runOpenAlexCmd(t, "rate-limit", "--data-source", "live", "--no-cache")
	restore()
	if err != nil {
		t.Fatalf("rate-limit table live: %v", err)
	}
	if !strings.Contains(stdout, "rate-limit 01") {
		t.Fatalf("rate-limit table stdout = %s", stdout)
	}

	restore = withFakeOpenAlexTTY(t)
	var flags rootFlags
	root := newRootCmd(&flags)
	root.SetOut(failingWriter{})
	root.SetErr(&bytes.Buffer{})
	root.SetArgs([]string{"rate-limit", "--data-source", "live", "--no-cache"})
	if err = root.Execute(); err == nil {
		t.Fatalf("rate-limit table writer error: got nil")
	}
	restore()

	errorSrv := newOpenAlexStaticServer(t, http.StatusBadRequest, `{"error":"boom"}`)
	defer errorSrv.Close()
	t.Setenv("OPENALEX_BASE_URL", errorSrv.URL)
	if _, _, err = runOpenAlexCmd(t, "rate-limit", "--data-source", "live", "--no-cache"); err == nil {
		t.Fatalf("rate-limit API error: got nil")
	}

	malformedSrv := newOpenAlexStaticServer(t, http.StatusOK, `{`)
	defer malformedSrv.Close()
	t.Setenv("OPENALEX_BASE_URL", malformedSrv.URL)
	if _, _, err = runOpenAlexCmd(t, "rate-limit", "--json", "--data-source", "live", "--no-cache"); err != nil {
		t.Fatalf("rate-limit malformed JSON is wrapped as string, got err: %v", err)
	}
}

func TestOpenAlexListPromoted_DryRunLiveAndErrorBranches(t *testing.T) {
	srv := newOpenAlexMockServer(t)
	defer srv.Close()
	t.Setenv("OPENALEX_BASE_URL", srv.URL)

	cases := []struct {
		name       string
		cmd        string
		errorFlags []string
		objectArgs []string
		want       string
	}{
		{name: "institution-types", cmd: "institution-types", errorFlags: []string{"--search", "fail"}, objectArgs: []string{"--search", "object"}, want: "institution-types 01"},
		{name: "licenses", cmd: "licenses", errorFlags: []string{"--search", "fail"}, objectArgs: []string{"--search", "object"}, want: "licenses 01"},
		{name: "source-types", cmd: "source-types", errorFlags: []string{"--search", "fail"}, objectArgs: []string{"--search", "object"}, want: "source-types 01"},
		{name: "text", cmd: "text", errorFlags: []string{"--title", "fail"}, objectArgs: []string{"--title", "object"}, want: "topics 01"},
		{name: "work-types", cmd: "work-types", errorFlags: []string{"--search", "fail"}, objectArgs: []string{"--search", "object"}, want: "work-types 01"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stdout, _, err := runOpenAlexCmd(t, tc.cmd, "--agent", "--dry-run", "--data-source", "live", "--filter", "works_count:>10", "--sort", "-works_count", "--per-page", "10", "--page", "1", "--cursor", "*", "--sample", "2", "--group-by", "type")
			if tc.cmd == "text" {
				stdout, _, err = runOpenAlexCmd(t, tc.cmd, "--agent", "--dry-run", "--data-source", "live", "--title", "Graphene", "--abstract", "Carbon lattice")
			}
			if err != nil {
				t.Fatalf("%s dry-run: %v", tc.cmd, err)
			}
			if !strings.Contains(stdout, `"dry_run": true`) {
				t.Fatalf("%s dry-run stdout = %s", tc.cmd, stdout)
			}

			stdout, _, err = runOpenAlexCmd(t, tc.cmd, "--json", "--data-source", "live", "--no-cache", "--select", "id,display_name")
			if err != nil {
				t.Fatalf("%s json live: %v", tc.cmd, err)
			}
			if !strings.Contains(stdout, `"meta"`) {
				t.Fatalf("%s json stdout = %s", tc.cmd, stdout)
			}

			stdout, _, err = runOpenAlexCmd(t, tc.cmd, "--agent", "--data-source", "live", "--no-cache")
			if err != nil {
				t.Fatalf("%s compact live: %v", tc.cmd, err)
			}
			if !strings.Contains(stdout, `"meta"`) {
				t.Fatalf("%s compact stdout = %s", tc.cmd, stdout)
			}

			restore := withFakeOpenAlexTTY(t)
			stdout, _, err = runOpenAlexCmd(t, tc.cmd, "--data-source", "live", "--no-cache")
			restore()
			if err != nil {
				t.Fatalf("%s table live: %v", tc.cmd, err)
			}
			if !strings.Contains(stdout, tc.want) {
				t.Fatalf("%s table stdout = %s", tc.cmd, stdout)
			}

			args := append([]string{tc.cmd, "--plain", "--data-source", "live", "--no-cache"}, tc.objectArgs...)
			stdout, _, err = runOpenAlexCmd(t, args...)
			if err != nil {
				t.Fatalf("%s plain object live: %v", tc.cmd, err)
			}
			if !strings.Contains(stdout, "object") {
				t.Fatalf("%s plain stdout = %s", tc.cmd, stdout)
			}

			args = append([]string{tc.cmd, "--data-source", "live", "--no-cache"}, tc.errorFlags...)
			if _, _, err = runOpenAlexCmd(t, args...); err == nil {
				t.Fatalf("%s API error: got nil", tc.cmd)
			}
		})
	}
}

func TestOpenAlexPromoted_ConfigParseErrors(t *testing.T) {
	badConfig := filepath.Join(t.TempDir(), "bad.toml")
	if err := os.WriteFile(badConfig, []byte("base_url = [\n"), 0o600); err != nil {
		t.Fatalf("write bad config: %v", err)
	}
	cases := [][]string{
		{"autocomplete", "--config", badConfig, "--dry-run", "--data-source", "live", "--q", "graphene"},
		{"institution-types", "--config", badConfig, "--dry-run", "--data-source", "live"},
		{"licenses", "--config", badConfig, "--dry-run", "--data-source", "live"},
		{"rate-limit", "--config", badConfig, "--dry-run", "--data-source", "live"},
		{"source-types", "--config", badConfig, "--dry-run", "--data-source", "live"},
		{"text", "--config", badConfig, "--dry-run", "--data-source", "live", "--title", "Graphene"},
		{"work-types", "--config", badConfig, "--dry-run", "--data-source", "live"},
	}
	for _, args := range cases {
		if _, _, err := runOpenAlexCmd(t, args...); err == nil || !strings.Contains(err.Error(), "parsing config") {
			t.Fatalf("%v err = %v, want parsing config", args, err)
		}
	}
}
