// Copyright 2026 yattalo. Licensed under Apache-2.0. See LICENSE.
// Manual tests for Gazzetta Ufficiale RSS commands. They pin the real
// official RSS slugs discovered from the live site while using httptest
// fixtures for deterministic coverage.

package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type gazzettaMockHandler struct {
	t        *testing.T
	wantPath string
	wantMeth string
	respCode int
	respBody string
	hits     int
	lastUA   string
	lastAcc  string
}

func (m *gazzettaMockHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	m.hits++
	m.lastUA = r.Header.Get("User-Agent")
	m.lastAcc = r.Header.Get("Accept")
	if m.wantMeth != "" && r.Method != m.wantMeth {
		m.t.Errorf("method = %q want %q (path=%s)", r.Method, m.wantMeth, r.URL.Path)
	}
	if m.wantPath != "" && r.URL.Path != m.wantPath {
		m.t.Errorf("path = %q want %q", r.URL.Path, m.wantPath)
	}
	w.Header().Set("Content-Type", "application/rss+xml")
	if m.respCode == 0 {
		w.WriteHeader(http.StatusOK)
	} else {
		w.WriteHeader(m.respCode)
	}
	if m.respBody != "" {
		_, _ = w.Write([]byte(m.respBody))
	}
}

func newGazzettaTestServer(t *testing.T, h http.Handler) (*httptest.Server, func()) {
	t.Helper()
	srv := httptest.NewServer(h)
	prevBase, hadBase := os.LookupEnv("GAZZETTA_UFFICIALE_BASE_URL")
	prevConfig, hadConfig := os.LookupEnv("GAZZETTA_UFFICIALE_CONFIG")
	if err := os.Setenv("GAZZETTA_UFFICIALE_BASE_URL", srv.URL); err != nil {
		t.Fatalf("setenv base url: %v", err)
	}
	if err := os.Setenv("GAZZETTA_UFFICIALE_CONFIG", filepath.Join(t.TempDir(), "no-such-config.toml")); err != nil {
		t.Fatalf("setenv config: %v", err)
	}
	cleanup := func() {
		srv.Close()
		restoreGazzettaEnv("GAZZETTA_UFFICIALE_BASE_URL", prevBase, hadBase)
		restoreGazzettaEnv("GAZZETTA_UFFICIALE_CONFIG", prevConfig, hadConfig)
	}
	return srv, cleanup
}

func restoreGazzettaEnv(key, value string, had bool) {
	if had {
		_ = os.Setenv(key, value)
		return
	}
	_ = os.Unsetenv(key)
}

func runGazzettaCmd(t *testing.T, args ...string) (stdout string, stderr string, err error) {
	t.Helper()
	var flags rootFlags
	root := newRootCmd(&flags)
	var outBuf, errBuf bytes.Buffer
	root.SetOut(&outBuf)
	root.SetErr(&errBuf)
	root.SetArgs(args)
	err = root.Execute()
	return outBuf.String(), errBuf.String(), err
}

func runGazzettaCmdWithOutput(t *testing.T, out io.Writer, args ...string) (stderr string, err error) {
	t.Helper()
	var flags rootFlags
	root := newRootCmd(&flags)
	var errBuf bytes.Buffer
	root.SetOut(out)
	root.SetErr(&errBuf)
	root.SetArgs(args)
	err = root.Execute()
	return errBuf.String(), err
}

type failingGazzettaWriter struct{}

func (failingGazzettaWriter) Write([]byte) (int, error) {
	return 0, errors.New("writer failed")
}

func withFakeGazzettaTTY(t *testing.T) func() {
	t.Helper()
	prev := isTerminal
	isTerminal = func(io.Writer) bool { return true }
	return func() { isTerminal = prev }
}

func rssCommandCases() []struct {
	name string
	args []string
	path string
} {
	return []struct {
		name string
		args []string
		path string
	}{
		{"concorsi", []string{"rss", "concorsi"}, "/rss/S4"},
		{"contratti-pubblici", []string{"rss", "contratti-pubblici"}, "/rss/S5"},
		{"corte-costituzionale", []string{"rss", "corte-costituzionale"}, "/rss/S1"},
		{"parte-seconda", []string{"rss", "parte-seconda"}, "/rss/P2"},
		{"regioni", []string{"rss", "regioni"}, "/rss/S3"},
		{"serie-generale", []string{"rss", "serie-generale"}, "/rss/SG"},
		{"unione-europea", []string{"rss", "unione-europea"}, "/rss/S2"},
	}
}

const gazzettaRSSFixture = `<?xml version="1.0" encoding="UTF-8"?><rss><channel><title>Gazzetta Ufficiale</title><item><title>Serie Generale n. 118</title></item></channel></rss>`

func TestRss_ParentCmd_RegistersAllSubcommands(t *testing.T) {
	var flags rootFlags
	cmd := newRssCmd(&flags)
	got := map[string]bool{}
	for _, sub := range cmd.Commands() {
		got[sub.Name()] = true
	}
	for _, tc := range rssCommandCases() {
		if !got[tc.name] {
			t.Errorf("missing subcommand %q (have %v)", tc.name, got)
		}
	}
}

func TestRss_ParentCmd_NoSubcommand(t *testing.T) {
	out, errOut, err := runGazzettaCmd(t, "rss")
	if err != nil {
		t.Fatalf("err = %v\nstdout=%s\nstderr=%s", err, out, errOut)
	}
	combined := out + errOut
	for _, want := range []string{"serie-generale", "corte-costituzionale", "parte-seconda"} {
		if !strings.Contains(combined, want) {
			t.Errorf("help output missing %q: %s", want, combined)
		}
	}
}

func TestRssEndpoints_HappyPath_JSON(t *testing.T) {
	for _, tc := range rssCommandCases() {
		t.Run(tc.name, func(t *testing.T) {
			h := &gazzettaMockHandler{t: t, wantPath: tc.path, wantMeth: "GET", respBody: gazzettaRSSFixture}
			_, cleanup := newGazzettaTestServer(t, h)
			defer cleanup()

			args := append([]string{}, tc.args...)
			args = append(args, "--data-source", "live", "--json", "--no-cache", "--no-input")
			stdout, stderr, err := runGazzettaCmd(t, args...)
			if err != nil {
				t.Fatalf("err = %v\nstderr=%s", err, stderr)
			}
			if h.hits != 1 {
				t.Fatalf("server hits = %d want 1", h.hits)
			}
			if !strings.Contains(h.lastUA, "Mozilla/5.0") {
				t.Fatalf("user-agent = %q, want browser-shaped default", h.lastUA)
			}
			if h.lastAcc != "application/json" {
				t.Fatalf("accept = %q want application/json", h.lastAcc)
			}
			var got map[string]any
			if err := json.Unmarshal([]byte(stdout), &got); err != nil {
				t.Fatalf("invalid JSON envelope: %v\nstdout=%s", err, stdout)
			}
			meta, ok := got["meta"].(map[string]any)
			if !ok {
				t.Fatalf("missing meta envelope: %s", stdout)
			}
			if meta["source"] != "live" {
				t.Fatalf("meta.source = %v want live", meta["source"])
			}
			result, ok := got["results"].(string)
			if !ok || !strings.Contains(result, "Serie Generale n. 118") {
				t.Fatalf("results did not preserve RSS XML string: %#v", got["results"])
			}
		})
	}
}

func TestRssEndpoints_DryRun(t *testing.T) {
	for _, tc := range rssCommandCases() {
		t.Run(tc.name, func(t *testing.T) {
			stdout, _, err := runGazzettaCmd(t, append(tc.args, "--dry-run", "--data-source", "live", "--agent")...)
			if err != nil {
				t.Fatalf("err = %v", err)
			}
			var got map[string]any
			if err := json.Unmarshal([]byte(stdout), &got); err != nil {
				t.Fatalf("invalid dry-run JSON envelope: %v\nstdout=%s", err, stdout)
			}
			results, ok := got["results"].(map[string]any)
			if !ok || results["dry_run"] != true {
				t.Fatalf("dry-run envelope missing results.dry_run=true: %s", stdout)
			}
		})
	}
}

func TestRssEndpoints_APIErrors(t *testing.T) {
	for _, tc := range rssCommandCases() {
		t.Run(tc.name, func(t *testing.T) {
			h := &gazzettaMockHandler{t: t, wantPath: tc.path, wantMeth: "GET", respCode: http.StatusBadRequest, respBody: `bad request`}
			_, cleanup := newGazzettaTestServer(t, h)
			defer cleanup()

			_, stderr, err := runGazzettaCmd(t, append(tc.args, "--data-source", "live", "--json", "--no-cache", "--no-input")...)
			if err == nil {
				t.Fatalf("expected API error")
			}
			if !strings.Contains(err.Error()+stderr, "HTTP 400") {
				t.Fatalf("error = %v stderr=%s", err, stderr)
			}
		})
	}
}

func TestRssEndpoints_OutputModes(t *testing.T) {
	for _, tc := range rssCommandCases() {
		t.Run(tc.name+"/quiet", func(t *testing.T) {
			_, cleanup := newGazzettaTestServer(t, &gazzettaMockHandler{t: t, wantPath: tc.path, wantMeth: "GET", respBody: gazzettaRSSFixture})
			defer cleanup()
			stdout, stderr, err := runGazzettaCmd(t, append(tc.args, "--data-source", "live", "--quiet", "--no-cache", "--no-input")...)
			if err != nil {
				t.Fatalf("err = %v stderr=%s", err, stderr)
			}
			if stdout != "" {
				t.Fatalf("quiet stdout = %q", stdout)
			}
		})

		t.Run(tc.name+"/plain", func(t *testing.T) {
			_, cleanup := newGazzettaTestServer(t, &gazzettaMockHandler{t: t, wantPath: tc.path, wantMeth: "GET", respBody: gazzettaRSSFixture})
			defer cleanup()
			stdout, stderr, err := runGazzettaCmd(t, append(tc.args, "--data-source", "live", "--plain", "--no-cache", "--no-input")...)
			if err != nil {
				t.Fatalf("err = %v stderr=%s", err, stderr)
			}
			if !strings.Contains(stdout, "Gazzetta Ufficiale") {
				t.Fatalf("plain output missing RSS body: %s", stdout)
			}
		})

		t.Run(tc.name+"/tty-json-fallback", func(t *testing.T) {
			defer withFakeGazzettaTTY(t)()
			_, cleanup := newGazzettaTestServer(t, &gazzettaMockHandler{t: t, wantPath: tc.path, wantMeth: "GET", respBody: gazzettaRSSFixture})
			defer cleanup()
			stdout, stderr, err := runGazzettaCmd(t, append(tc.args, "--data-source", "live", "--no-cache", "--no-input")...)
			if err != nil {
				t.Fatalf("err = %v stderr=%s", err, stderr)
			}
			if !strings.Contains(stdout, "Gazzetta Ufficiale") {
				t.Fatalf("tty fallback output missing RSS body: %s", stdout)
			}
		})
	}
}

func TestRssEndpoints_SelectJSON(t *testing.T) {
	for _, tc := range rssCommandCases() {
		t.Run(tc.name, func(t *testing.T) {
			_, cleanup := newGazzettaTestServer(t, &gazzettaMockHandler{t: t, wantPath: tc.path, wantMeth: "GET", respBody: `[{"id":"A","title":"Documento","drop":"x"}]`})
			defer cleanup()
			stdout, stderr, err := runGazzettaCmd(t, append(tc.args, "--data-source", "live", "--select", "title", "--json", "--no-cache", "--no-input")...)
			if err != nil {
				t.Fatalf("err = %v stderr=%s", err, stderr)
			}
			if !strings.Contains(stdout, "Documento") || strings.Contains(stdout, `"drop"`) {
				t.Fatalf("select output not filtered as expected: %s", stdout)
			}
		})
	}
}

func TestRssEndpoints_TTYArrayTable(t *testing.T) {
	for _, tc := range rssCommandCases() {
		t.Run(tc.name, func(t *testing.T) {
			defer withFakeGazzettaTTY(t)()
			_, cleanup := newGazzettaTestServer(t, &gazzettaMockHandler{t: t, wantPath: tc.path, wantMeth: "GET", respBody: `[{"id":"A","title":"Documento"}]`})
			defer cleanup()
			stdout, stderr, err := runGazzettaCmd(t, append(tc.args, "--data-source", "live", "--no-cache", "--no-input")...)
			if err != nil {
				t.Fatalf("err = %v stderr=%s", err, stderr)
			}
			if !strings.Contains(stdout, "Documento") {
				t.Fatalf("table output missing row: %s", stdout)
			}
			if !strings.Contains(stderr, "1 results (live)") {
				t.Fatalf("stderr missing live provenance: %s", stderr)
			}
		})
	}
}

func TestRssEndpoints_TTYArrayTableManyItems(t *testing.T) {
	var b strings.Builder
	b.WriteString("[")
	for i := 0; i < 25; i++ {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(`{"id":"`)
		b.WriteString(string(rune('A' + i%26)))
		b.WriteString(`","title":"Documento"}`)
	}
	b.WriteString("]")

	for _, tc := range rssCommandCases() {
		t.Run(tc.name, func(t *testing.T) {
			defer withFakeGazzettaTTY(t)()
			_, cleanup := newGazzettaTestServer(t, &gazzettaMockHandler{t: t, wantPath: tc.path, wantMeth: "GET", respBody: b.String()})
			defer cleanup()
			stdout, stderr, err := runGazzettaCmd(t, append(tc.args, "--data-source", "live", "--no-cache", "--no-input")...)
			if err != nil {
				t.Fatalf("err = %v stderr=%s", err, stderr)
			}
			if !strings.Contains(stdout, "Documento") {
				t.Fatalf("table output missing row: %s", stdout)
			}
		})
	}
}

func TestRssEndpoints_TTYArrayTableWriteError(t *testing.T) {
	for _, tc := range rssCommandCases() {
		t.Run(tc.name, func(t *testing.T) {
			defer withFakeGazzettaTTY(t)()
			_, cleanup := newGazzettaTestServer(t, &gazzettaMockHandler{t: t, wantPath: tc.path, wantMeth: "GET", respBody: `[{"id":"A","title":"Documento"}]`})
			defer cleanup()
			_, err := runGazzettaCmdWithOutput(t, failingGazzettaWriter{}, append(tc.args, "--data-source", "live", "--no-cache", "--no-input")...)
			if err == nil {
				t.Fatalf("expected writer error")
			}
		})
	}
}

func TestRssEndpoints_NewClientConfigError(t *testing.T) {
	prevConfig, hadConfig := os.LookupEnv("GAZZETTA_UFFICIALE_CONFIG")
	t.Cleanup(func() {
		restoreGazzettaEnv("GAZZETTA_UFFICIALE_CONFIG", prevConfig, hadConfig)
	})
	badConfig := filepath.Join(t.TempDir(), "bad.toml")
	if err := os.WriteFile(badConfig, []byte("not = [valid"), 0o600); err != nil {
		t.Fatalf("write bad config: %v", err)
	}
	if err := os.Setenv("GAZZETTA_UFFICIALE_CONFIG", badConfig); err != nil {
		t.Fatalf("set config env: %v", err)
	}
	for _, tc := range rssCommandCases() {
		t.Run(tc.name, func(t *testing.T) {
			_, stderr, err := runGazzettaCmd(t, append(tc.args, "--data-source", "live", "--json", "--no-cache", "--no-input")...)
			if err == nil {
				t.Fatalf("expected config error")
			}
			if !strings.Contains(err.Error()+stderr, "config") {
				t.Fatalf("error = %v stderr=%s", err, stderr)
			}
		})
	}
}
