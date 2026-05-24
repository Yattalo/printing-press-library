// Copyright 2026 magoo242. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type errWriter struct{}

func (errWriter) Write([]byte) (int, error) {
	return 0, io.ErrClosedPipe
}

func restoreEdgarEnv(key, value string, had bool) {
	if had {
		_ = os.Setenv(key, value)
		return
	}
	_ = os.Unsetenv(key)
}

func withEdgarPromotedEnv(t *testing.T, baseURL string) func() {
	t.Helper()
	home := t.TempDir()
	prevBase, hadBase := os.LookupEnv("EDGAR_BASE_URL")
	prevConfig, hadConfig := os.LookupEnv("EDGAR_CONFIG")
	prevHome, hadHome := os.LookupEnv("HOME")
	prevContact, hadContact := os.LookupEnv("COMPANY_PP_CONTACT_EMAIL")
	if err := os.Setenv("EDGAR_BASE_URL", baseURL); err != nil {
		t.Fatalf("set EDGAR_BASE_URL: %v", err)
	}
	if err := os.Setenv("EDGAR_CONFIG", filepath.Join(home, "missing-config.toml")); err != nil {
		t.Fatalf("set EDGAR_CONFIG: %v", err)
	}
	if err := os.Setenv("HOME", home); err != nil {
		t.Fatalf("set HOME: %v", err)
	}
	if err := os.Setenv("COMPANY_PP_CONTACT_EMAIL", "agent@example.com"); err != nil {
		t.Fatalf("set COMPANY_PP_CONTACT_EMAIL: %v", err)
	}
	return func() {
		restoreEdgarEnv("EDGAR_BASE_URL", prevBase, hadBase)
		restoreEdgarEnv("EDGAR_CONFIG", prevConfig, hadConfig)
		restoreEdgarEnv("HOME", prevHome, hadHome)
		restoreEdgarEnv("COMPANY_PP_CONTACT_EMAIL", prevContact, hadContact)
	}
}

func runEdgarPromotedCmd(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	var flags rootFlags
	root := newRootCmd(&flags)
	var stdout, stderr bytes.Buffer
	root.SetOut(&stdout)
	root.SetErr(&stderr)
	root.SetArgs(args)
	err := root.Execute()
	return stdout.String(), stderr.String(), err
}

func newEdgarCompanyfactsServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/xbrl/companyfacts/CIK0000320193.json", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("companyfacts method = %s, want GET", r.Method)
		}
		if got := r.URL.Query().Get("concept"); got != "Revenues" && got != "" {
			t.Errorf("concept query = %q", got)
		}
		if ua := r.Header.Get("User-Agent"); !strings.Contains(ua, "agent@example.com") {
			t.Errorf("User-Agent = %q, want configured contact", ua)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"status":"success","data":[{"cik":"0000320193","concept":"Revenues","value":123}]}`)
	})
	mux.HandleFunc("/api/xbrl/companyfacts/CIK0000000000.json", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"missing"}`, http.StatusNotFound)
	})
	mux.HandleFunc("/api/xbrl/companyfacts/CIK0000000001.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"status":"success","data":{"cik":"0000000001","name":"ObjectCo"}}`)
	})
	mux.HandleFunc("/api/xbrl/companyfacts/CIK0000000025.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		items := make([]map[string]any, 25)
		for i := range items {
			items[i] = map[string]any{
				"cik":     "0000000025",
				"concept": fmt.Sprintf("Concept%d", i),
				"value":   i,
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "success", "data": items})
	})
	return httptest.NewServer(mux)
}

func newEdgarEftsServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/LATEST/search-index", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("efts method = %s, want GET", r.Method)
		}
		if r.URL.Query().Get("q") == "bad" {
			http.Error(w, `{"error":"missing"}`, http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		count := 1
		if r.URL.Query().Get("q") == "bulk" {
			count = 25
		}
		items := make([]map[string]any, count)
		for i := range items {
			items[i] = map[string]any{
				"accession": fmt.Sprintf("0000320193-24-%06d", i),
				"form":      "8-K",
				"company":   "Apple Inc.",
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "success", "data": items})
	})
	return httptest.NewServer(mux)
}

func TestEdgarPromotedCompanyfactsCommand(t *testing.T) {
	srv := newEdgarCompanyfactsServer(t)
	defer srv.Close()
	cleanup := withEdgarPromotedEnv(t, srv.URL)
	defer cleanup()

	stdout, _, err := runEdgarPromotedCmd(t, "companyfacts", "0000320193", "--concept", "Revenues", "--json", "--no-cache")
	if err != nil {
		t.Fatalf("companyfacts live: %v", err)
	}
	if !strings.Contains(stdout, `"source": "live"`) || !strings.Contains(stdout, `"concept": "Revenues"`) {
		t.Fatalf("companyfacts output missing provenance/result: %s", stdout)
	}

	stdout, _, err = runEdgarPromotedCmd(t, "companyfacts", "0000320193", "--json", "--select", "cik,concept", "--no-cache")
	if err != nil {
		t.Fatalf("companyfacts select: %v", err)
	}
	if strings.Contains(stdout, `"value"`) || !strings.Contains(stdout, `"cik": "0000320193"`) {
		t.Fatalf("companyfacts select output unexpected: %s", stdout)
	}

	stdout, _, err = runEdgarPromotedCmd(t, "companyfacts", "0000320193", "--json", "--compact", "--no-cache")
	if err != nil {
		t.Fatalf("companyfacts compact: %v", err)
	}
	if !strings.Contains(stdout, `"source": "live"`) {
		t.Fatalf("companyfacts compact output missing provenance: %s", stdout)
	}

	stdout, _, err = runEdgarPromotedCmd(t, "companyfacts", "0000000001", "--json", "--no-cache")
	if err != nil {
		t.Fatalf("companyfacts object: %v", err)
	}
	if !strings.Contains(stdout, `"name": "ObjectCo"`) {
		t.Fatalf("companyfacts object output missing object data: %s", stdout)
	}

	stdout, _, err = runEdgarPromotedCmd(t, "companyfacts", "0000320193", "--plain", "--no-cache")
	if err != nil {
		t.Fatalf("companyfacts plain: %v", err)
	}
	if !strings.Contains(stdout, `"concept": "Revenues"`) {
		t.Fatalf("companyfacts plain output missing raw payload: %s", stdout)
	}

	forceTerminalForTests = true
	stdout, _, err = runEdgarPromotedCmd(t, "companyfacts", "0000000025", "--no-cache")
	forceTerminalForTests = false
	if err != nil {
		t.Fatalf("companyfacts human table: %v", err)
	}
	if !strings.Contains(stdout, "CONCEPT") || !strings.Contains(stdout, "Concept24") {
		t.Fatalf("companyfacts human table output unexpected: %s", stdout)
	}
}

func TestEdgarPromotedCompanyfactsErrors(t *testing.T) {
	srv := newEdgarCompanyfactsServer(t)
	defer srv.Close()
	cleanup := withEdgarPromotedEnv(t, srv.URL)
	defer cleanup()

	stdout, _, err := runEdgarPromotedCmd(t, "companyfacts", "--json")
	if err == nil {
		t.Fatal("companyfacts missing CIK should error")
	}
	if !strings.Contains(stdout, `"error": "cik is required"`) {
		t.Fatalf("companyfacts missing CIK JSON envelope not printed: %s", stdout)
	}
	if _, _, err = runEdgarPromotedCmd(t, "companyfacts", "0000000000", "--json", "--no-cache"); err == nil {
		t.Fatal("companyfacts 404 should error")
	}

	badCfg := filepath.Join(t.TempDir(), "bad.toml")
	if err := os.WriteFile(badCfg, []byte("base_url = ["), 0o600); err != nil {
		t.Fatalf("write bad config: %v", err)
	}
	oldConfig, hadConfig := os.LookupEnv("EDGAR_CONFIG")
	_ = os.Setenv("EDGAR_CONFIG", badCfg)
	if _, _, err = runEdgarPromotedCmd(t, "companyfacts", "0000320193", "--json"); err == nil {
		t.Fatal("companyfacts bad config should fail")
	}
	restoreEdgarEnv("EDGAR_CONFIG", oldConfig, hadConfig)

	var flags rootFlags
	root := newRootCmd(&flags)
	root.SetOut(errWriter{})
	root.SetArgs([]string{"companyfacts", "--json"})
	if err := root.Execute(); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("companyfacts missing CIK writer error = %v, want ErrClosedPipe", err)
	}
}

func TestEdgarPromotedEftsCommand(t *testing.T) {
	srv := newEdgarEftsServer(t)
	defer srv.Close()
	oldEndpoint := eftsEndpoint
	eftsEndpoint = srv.URL + "/LATEST/search-index"
	defer func() { eftsEndpoint = oldEndpoint }()
	cleanup := withEdgarPromotedEnv(t, "https://data.sec.gov")
	defer cleanup()

	stdout, _, err := runEdgarPromotedCmd(t, "efts", "merger", "--forms", "8-K,10-K", "--date-range", "2024-01-01,2024-12-31", "--ciks", "0000320193", "--json", "--dry-run", "--no-cache")
	if err != nil {
		t.Fatalf("efts dry-run: %v", err)
	}
	if !strings.Contains(stdout, `"dry_run": true`) || !strings.Contains(stdout, `"source": "live"`) {
		t.Fatalf("efts dry-run output missing envelope: %s", stdout)
	}

	stdout, _, err = runEdgarPromotedCmd(t, "efts", "merger", "--json", "--compact", "--dry-run", "--no-cache")
	if err != nil {
		t.Fatalf("efts compact dry-run: %v", err)
	}
	var envelope map[string]any
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("efts compact output is not JSON: %v: %s", err, stdout)
	}

	stdout, _, err = runEdgarPromotedCmd(t, "efts", "merger", "--json", "--select", "accession,form", "--no-cache")
	if err != nil {
		t.Fatalf("efts select live: %v", err)
	}
	if strings.Contains(stdout, `"company"`) || !strings.Contains(stdout, `"accession"`) {
		t.Fatalf("efts select output unexpected: %s", stdout)
	}

	stdout, _, err = runEdgarPromotedCmd(t, "efts", "merger", "--plain", "--no-cache")
	if err != nil {
		t.Fatalf("efts plain live: %v", err)
	}
	if !strings.Contains(stdout, `"form": "8-K"`) {
		t.Fatalf("efts plain output missing result: %s", stdout)
	}

	forceTerminalForTests = true
	stdout, _, err = runEdgarPromotedCmd(t, "efts", "bulk", "--no-cache")
	forceTerminalForTests = false
	if err != nil {
		t.Fatalf("efts human table: %v", err)
	}
	if !strings.Contains(stdout, "ACCESSION") || !strings.Contains(stdout, "0000320193-24-000024") {
		t.Fatalf("efts human table output unexpected: %s", stdout)
	}
}

func TestEdgarPromotedEftsErrors(t *testing.T) {
	cleanup := withEdgarPromotedEnv(t, "https://data.sec.gov")
	defer cleanup()

	stdout, _, err := runEdgarPromotedCmd(t, "efts", "--json")
	if err == nil {
		t.Fatal("efts missing query should error")
	}
	if !strings.Contains(stdout, `"error": "q is required"`) {
		t.Fatalf("efts missing query JSON envelope not printed: %s", stdout)
	}

	srv := newEdgarEftsServer(t)
	defer srv.Close()
	oldEndpoint := eftsEndpoint
	eftsEndpoint = srv.URL + "/LATEST/search-index"
	defer func() { eftsEndpoint = oldEndpoint }()
	if _, _, err = runEdgarPromotedCmd(t, "efts", "bad", "--json", "--no-cache"); err == nil {
		t.Fatal("efts 404 should error")
	}

	badCfg := filepath.Join(t.TempDir(), "bad.toml")
	if err := os.WriteFile(badCfg, []byte("base_url = ["), 0o600); err != nil {
		t.Fatalf("write bad config: %v", err)
	}
	oldConfig, hadConfig := os.LookupEnv("EDGAR_CONFIG")
	_ = os.Setenv("EDGAR_CONFIG", badCfg)
	if _, _, err = runEdgarPromotedCmd(t, "efts", "merger", "--json", "--dry-run"); err == nil {
		t.Fatal("efts bad config should fail")
	}
	restoreEdgarEnv("EDGAR_CONFIG", oldConfig, hadConfig)

	var flags rootFlags
	root := newRootCmd(&flags)
	root.SetOut(errWriter{})
	root.SetArgs([]string{"efts", "--json"})
	if err := root.Execute(); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("efts missing query writer error = %v, want ErrClosedPipe", err)
	}
}
