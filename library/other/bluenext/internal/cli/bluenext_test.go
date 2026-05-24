// Copyright 2026 yattalo. Licensed under Apache-2.0. See LICENSE.
// Manual tests for BlueNext custom resource commands. They cover the
// read-only POST endpoints captured from the portal without touching live data.

package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type bluenextMockHandler struct {
	t        *testing.T
	wantPath string
	wantMeth string
	respCode int
	respBody string
	hits     int
	lastBody []byte
	lastAuth string
	lastQry  url.Values
}

func (m *bluenextMockHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	m.hits++
	m.lastAuth = r.Header.Get("Authorization")
	m.lastQry = r.URL.Query()
	if r.Body != nil {
		m.lastBody, _ = io.ReadAll(r.Body)
	}
	if m.wantMeth != "" && r.Method != m.wantMeth {
		m.t.Errorf("method = %q want %q (path=%s)", r.Method, m.wantMeth, r.URL.Path)
	}
	if m.wantPath != "" && r.URL.Path != m.wantPath {
		m.t.Errorf("path = %q want %q", r.URL.Path, m.wantPath)
	}
	w.Header().Set("Content-Type", "application/json")
	if m.respCode == 0 {
		w.WriteHeader(http.StatusOK)
	} else {
		w.WriteHeader(m.respCode)
	}
	if m.respBody != "" {
		_, _ = w.Write([]byte(m.respBody))
	}
}

func newBluenextTestServer(t *testing.T, h http.Handler) (*httptest.Server, func()) {
	t.Helper()
	srv := httptest.NewServer(h)
	prevBase, hadBase := os.LookupEnv("BLUENEXT_BASE_URL")
	prevToken, hadToken := os.LookupEnv("BLUENEXT_TOKEN")
	prevConfig, hadConfig := os.LookupEnv("BLUENEXT_CONFIG")
	if err := os.Setenv("BLUENEXT_BASE_URL", srv.URL); err != nil {
		t.Fatalf("setenv base url: %v", err)
	}
	if err := os.Setenv("BLUENEXT_TOKEN", "test-jwt-token"); err != nil {
		t.Fatalf("setenv token: %v", err)
	}
	if err := os.Setenv("BLUENEXT_CONFIG", filepath.Join(t.TempDir(), "no-such-config.toml")); err != nil {
		t.Fatalf("setenv config: %v", err)
	}
	cleanup := func() {
		srv.Close()
		restoreEnv("BLUENEXT_BASE_URL", prevBase, hadBase)
		restoreEnv("BLUENEXT_TOKEN", prevToken, hadToken)
		restoreEnv("BLUENEXT_CONFIG", prevConfig, hadConfig)
	}
	return srv, cleanup
}

func restoreEnv(key, value string, had bool) {
	if had {
		_ = os.Setenv(key, value)
		return
	}
	_ = os.Unsetenv(key)
}

func runBluenextCmd(t *testing.T, args ...string) (stdout string, stderr string, err error) {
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

func runBluenextCmdWithOutput(t *testing.T, out io.Writer, args ...string) (stderr string, err error) {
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

type failingBluenextWriter struct{}

func (failingBluenextWriter) Write([]byte) (int, error) {
	return 0, errors.New("writer failed")
}

func withStdin(t *testing.T, input string) func() {
	t.Helper()
	old := os.Stdin
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	if _, err := w.WriteString(input); err != nil {
		t.Fatalf("write stdin fixture: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close stdin writer: %v", err)
	}
	os.Stdin = r
	return func() {
		os.Stdin = old
		_ = r.Close()
	}
}

func bluenextCommonIssuedFlags() []string {
	return []string{
		"--id", "body-id",
		"--decentralized-offices-filters", `[]`,
		"--filter-invoice-id", "filter-id",
		"--filter-invoice-type", "filter-type",
		"--filter-invoice-archived-state", "2",
		"--filter-invoice-count-records=true",
		"--filter-invoice-document-type", `{}`,
		"--filter-invoice-downloaded", "3",
		"--filter-invoice-downloaded-value", "4",
		"--filter-invoice-end-date", "2026-05-24T00:00:00",
		"--filter-invoice-export-grid-file=true",
		"--filter-invoice-final-state", `{}`,
		"--filter-invoice-format-type", `{}`,
		"--filter-invoice-only-b2-c", "1",
		"--filter-invoice-seen", "5",
		"--filter-invoice-seen-value", "6",
		"--filter-invoice-sended", "7",
		"--filter-invoice-start-date", "2026-05-01T00:00:00",
		"--filter-invoice-viewed", "8",
		"--filter-invoice-viewed-value", "9",
		"--info-params-grid-id", "grid-id",
		"--info-params-grid-type", "grid-type",
		"--info-params-grid-data-field", "invoiceDate",
		"--info-params-grid-order", "desc",
		"--info-params-grid-page", "1",
		"--info-params-grid-size", "50",
		"--init-value=true",
		"--last-response-ids", `[]`,
		"--total", "12",
	}
}

func bluenextCommonReceivedFlags() []string {
	return []string{
		"--id", "body-id",
		"--decentralized-offices-filters", `[]`,
		"--filter-invoice-id", "filter-id",
		"--filter-invoice-type", "filter-type",
		"--filter-invoice-archived-state", "2",
		"--filter-invoice-count-records=true",
		"--filter-invoice-document-type", `{}`,
		"--filter-invoice-downloaded", "3",
		"--filter-invoice-downloaded-value", "4",
		"--filter-invoice-end-date", "2026-05-24T00:00:00",
		"--filter-invoice-export-grid-file=true",
		"--filter-invoice-format-type", `{}`,
		"--filter-invoice-seen", "5",
		"--filter-invoice-seen-value", "6",
		"--filter-invoice-sended", "7",
		"--filter-invoice-start-date", "2026-05-01T00:00:00",
		"--filter-invoice-viewed", "8",
		"--filter-invoice-viewed-value", "9",
		"--info-params-grid-id", "grid-id",
		"--info-params-grid-type", "grid-type",
		"--info-params-grid-data-field", "invoiceDate",
		"--info-params-grid-order", "desc",
		"--info-params-grid-page", "1",
		"--info-params-grid-size", "50",
		"--init-value=true",
		"--last-response-ids", `[]`,
		"--total", "12",
	}
}

func bluenextCommonTrashedFlags() []string {
	return []string{
		"--type", "query-type",
		"--invoices-trashed", "query-trashed",
		"--total", "13",
		"--id", "body-id",
		"--decentralized-offices-filters", `[]`,
		"--filter-invoice-id", "filter-id",
		"--filter-invoice-type", "filter-type",
		"--filter-invoice-document-type", `{}`,
		"--filter-invoice-end-date", "2026-05-24T00:00:00",
		"--filter-invoice-export-grid-file=true",
		"--filter-invoice-sended", "7",
		"--filter-invoice-start-date", "2026-05-01T00:00:00",
		"--filter-invoice-type-document", "2",
		"--info-params-grid-id", "grid-id",
		"--info-params-grid-type", "grid-type",
		"--info-params-grid-data-field", "invoiceDate",
		"--info-params-grid-order", "desc",
		"--info-params-grid-page", "1",
		"--info-params-grid-size", "50",
		"--total-2", "12",
	}
}

func assertBluenextJSONBody(t *testing.T, raw []byte, wantKeys ...string) map[string]any {
	t.Helper()
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("request body is not JSON: %v\nbody=%s", err, string(raw))
	}
	for _, key := range wantKeys {
		if _, ok := got[key]; !ok {
			t.Fatalf("request body missing key %q: %s", key, string(raw))
		}
	}
	return got
}

func assertBluenextNestedJSONBody(t *testing.T, raw []byte, wantNested ...string) {
	t.Helper()
	got := assertBluenextJSONBody(t, raw, "$id")
	for _, key := range wantNested {
		nested, ok := got[key].(map[string]any)
		if !ok || len(nested) == 0 {
			t.Fatalf("request body missing non-empty nested object %q: %s", key, string(raw))
		}
	}
}

func withFakeBluenextTTY(t *testing.T) func() {
	t.Helper()
	prev := isTerminal
	isTerminal = func(io.Writer) bool { return true }
	return func() { isTerminal = prev }
}

func withoutBluenextFlag(args []string, flag string) []string {
	out := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == flag {
			if i+1 < len(args) && !strings.HasPrefix(args[i+1], "--") {
				i++
			}
			continue
		}
		if strings.HasPrefix(arg, flag+"=") {
			continue
		}
		out = append(out, arg)
	}
	return out
}

func TestBluenext_ParentCmd_RegistersAllSubcommands(t *testing.T) {
	var flags rootFlags
	cmd := newBluenextCmd(&flags)
	want := []string{"get-by-id", "list", "list-cashdesks", "list-received", "list-trashed"}
	got := map[string]bool{}
	for _, sub := range cmd.Commands() {
		got[sub.Name()] = true
	}
	for _, name := range want {
		if !got[name] {
			t.Errorf("missing subcommand %q (have %v)", name, got)
		}
	}
}

func TestBluenext_ParentCmd_NoSubcommand(t *testing.T) {
	out, errOut, err := runBluenextCmd(t, "bluenext")
	if err != nil {
		t.Fatalf("err = %v\nstdout=%s\nstderr=%s", err, out, errOut)
	}
	combined := out + errOut
	for _, want := range []string{"get-by-id", "list-received", "list-cashdesks"} {
		if !strings.Contains(combined, want) {
			t.Errorf("help output missing %q: %s", want, combined)
		}
	}
}

func TestBluenextEndpoints_StdinHappyPath_JSON(t *testing.T) {
	cases := []struct {
		name  string
		args  []string
		extra []string
		path  string
	}{
		{"list", []string{"bluenext", "list"}, nil, "/appportalsrv/api/bnx/appportal/edge/invoices-issued/getInvoicesIssued"},
		{"get-by-id", []string{"bluenext", "get-by-id"}, nil, "/appportalsrv/api/bnx/appportal/edge/invoices-issued/getInvoiceIssuedById"},
		{"list-cashdesks", []string{"bluenext", "list-cashdesks"}, []string{"--type", "example-value", "--cash-desks", "example-value"}, "/appportalsrv/api/bnx/appportal/edge/receipt/getLightCashDesks"},
		{"list-received", []string{"bluenext", "list-received"}, nil, "/appportalsrv/api/bnx/appportal/edge/invoices-received/getInvoicesReceived"},
		{"list-trashed", []string{"bluenext", "list-trashed"}, []string{"--type", "example-value", "--invoices-trashed", "example-value", "--total", "1"}, "/appportalsrv/api/bnx/appportal/edge/invoices-trashed/getInvoicesTrashed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := &bluenextMockHandler{t: t, wantPath: tc.path, wantMeth: "POST", respBody: `{"ok":true}`}
			_, cleanup := newBluenextTestServer(t, h)
			defer cleanup()
			restoreStdin := withStdin(t, `{"$id":"1"}`)
			defer restoreStdin()

			args := append([]string{}, tc.args...)
			args = append(args, tc.extra...)
			args = append(args, "--stdin", "--json", "--no-input")
			stdout, stderr, err := runBluenextCmd(t, args...)
			if err != nil {
				t.Fatalf("err = %v\nstderr=%s", err, stderr)
			}
			if h.hits != 1 {
				t.Fatalf("server hits = %d want 1", h.hits)
			}
			if h.lastAuth != "Bearer test-jwt-token" {
				t.Errorf("auth header = %q want Bearer test-jwt-token", h.lastAuth)
			}
			if !bytes.Contains(h.lastBody, []byte(`"$id":"1"`)) {
				t.Errorf("request body did not include stdin JSON: %s", string(h.lastBody))
			}
			var got map[string]any
			if err := json.Unmarshal([]byte(stdout), &got); err != nil {
				t.Fatalf("invalid JSON: %v\nstdout=%s", err, stdout)
			}
			if got["path"] != tc.path {
				t.Errorf("path = %v want %s", got["path"], tc.path)
			}
			if got["success"] != true {
				t.Errorf("success = %v want true", got["success"])
			}
		})
	}
}

func TestBluenextEndpoints_DryRunAllowsMissingRequiredFlags(t *testing.T) {
	cases := []struct {
		name string
		args []string
		path string
	}{
		{"list", []string{"bluenext", "list"}, "/appportalsrv/api/bnx/appportal/edge/invoices-issued/getInvoicesIssued"},
		{"get-by-id", []string{"bluenext", "get-by-id"}, "/appportalsrv/api/bnx/appportal/edge/invoices-issued/getInvoiceIssuedById"},
		{"list-cashdesks", []string{"bluenext", "list-cashdesks"}, "/appportalsrv/api/bnx/appportal/edge/receipt/getLightCashDesks"},
		{"list-received", []string{"bluenext", "list-received"}, "/appportalsrv/api/bnx/appportal/edge/invoices-received/getInvoicesReceived"},
		{"list-trashed", []string{"bluenext", "list-trashed"}, "/appportalsrv/api/bnx/appportal/edge/invoices-trashed/getInvoicesTrashed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			args := append(append([]string{}, tc.args...), "--dry-run", "--agent")
			stdout, stderr, err := runBluenextCmd(t, args...)
			if err != nil {
				t.Fatalf("err = %v\nstderr=%s", err, stderr)
			}
			if !strings.Contains(stdout, tc.path) {
				t.Errorf("dry-run output missing path %s:\n%s", tc.path, stdout)
			}
		})
	}
}

func TestBluenextEndpoints_FlagBodyHappyPath_JSON(t *testing.T) {
	cases := []struct {
		name       string
		args       []string
		path       string
		wantQuery  map[string]string
		assertBody func(*testing.T, []byte)
	}{
		{
			name: "get-by-id",
			args: []string{
				"bluenext", "get-by-id",
				"--id", "invoice-id",
				"--collection-id", "collection-id",
				"--media-id", "media-id",
			},
			path: "/appportalsrv/api/bnx/appportal/edge/invoices-issued/getInvoiceIssuedById",
			assertBody: func(t *testing.T, raw []byte) {
				got := assertBluenextJSONBody(t, raw, "$id", "collectionId", "mediaId")
				if got["mediaId"] != "media-id" {
					t.Fatalf("mediaId = %v", got["mediaId"])
				}
			},
		},
		{
			name: "list",
			args: append([]string{"bluenext", "list"}, bluenextCommonIssuedFlags()...),
			path: "/appportalsrv/api/bnx/appportal/edge/invoices-issued/getInvoicesIssued",
			assertBody: func(t *testing.T, raw []byte) {
				assertBluenextNestedJSONBody(t, raw, "filterInvoice", "infoParamsGrid")
			},
		},
		{
			name:      "list-cashdesks",
			args:      []string{"bluenext", "list-cashdesks", "--type", "query-type", "--cash-desks", "query-cashdesks", "--id", "body-id"},
			path:      "/appportalsrv/api/bnx/appportal/edge/receipt/getLightCashDesks",
			wantQuery: map[string]string{"$type": "query-type", "cashDesks": "query-cashdesks"},
			assertBody: func(t *testing.T, raw []byte) {
				assertBluenextJSONBody(t, raw, "$id")
			},
		},
		{
			name: "list-received",
			args: append([]string{"bluenext", "list-received"}, bluenextCommonReceivedFlags()...),
			path: "/appportalsrv/api/bnx/appportal/edge/invoices-received/getInvoicesReceived",
			assertBody: func(t *testing.T, raw []byte) {
				assertBluenextNestedJSONBody(t, raw, "filterInvoice", "infoParamsGrid")
			},
		},
		{
			name:      "list-trashed",
			args:      append([]string{"bluenext", "list-trashed"}, bluenextCommonTrashedFlags()...),
			path:      "/appportalsrv/api/bnx/appportal/edge/invoices-trashed/getInvoicesTrashed",
			wantQuery: map[string]string{"$type": "query-type", "invoicesTrashed": "query-trashed", "total": "13"},
			assertBody: func(t *testing.T, raw []byte) {
				assertBluenextNestedJSONBody(t, raw, "filterInvoice", "infoParamsGrid")
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := &bluenextMockHandler{t: t, wantPath: tc.path, wantMeth: "POST", respBody: `{"ok":true}`}
			_, cleanup := newBluenextTestServer(t, h)
			defer cleanup()

			args := append(append([]string{}, tc.args...), "--json", "--no-input")
			stdout, stderr, err := runBluenextCmd(t, args...)
			if err != nil {
				t.Fatalf("err = %v\nstderr=%s", err, stderr)
			}
			if h.hits != 1 {
				t.Fatalf("server hits = %d want 1", h.hits)
			}
			if tc.assertBody != nil {
				tc.assertBody(t, h.lastBody)
			}
			for key, want := range tc.wantQuery {
				if got := h.lastQry.Get(key); got != want {
					t.Fatalf("query %q = %q want %q", key, got, want)
				}
			}
			var got map[string]any
			if err := json.Unmarshal([]byte(stdout), &got); err != nil {
				t.Fatalf("invalid JSON envelope: %v\nstdout=%s", err, stdout)
			}
			if got["success"] != true {
				t.Fatalf("success = %v want true\nstdout=%s", got["success"], stdout)
			}
		})
	}
}

func TestBluenextEndpoints_InvalidJSONFlags(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "list decentralized offices",
			args: append([]string{"bluenext", "list"}, append(bluenextCommonIssuedFlags(), "--decentralized-offices-filters", "{")...),
			want: "parsing --decentralized-offices-filters JSON",
		},
		{
			name: "list document type",
			args: append([]string{"bluenext", "list"}, append(bluenextCommonIssuedFlags(), "--filter-invoice-document-type", "{")...),
			want: "parsing --filter-invoice-document-type JSON",
		},
		{
			name: "list final state",
			args: append([]string{"bluenext", "list"}, append(bluenextCommonIssuedFlags(), "--filter-invoice-final-state", "{")...),
			want: "parsing --filter-invoice-final-state JSON",
		},
		{
			name: "list format type",
			args: append([]string{"bluenext", "list"}, append(bluenextCommonIssuedFlags(), "--filter-invoice-format-type", "{")...),
			want: "parsing --filter-invoice-format-type JSON",
		},
		{
			name: "list last response",
			args: append([]string{"bluenext", "list"}, append(bluenextCommonIssuedFlags(), "--last-response-ids", "{")...),
			want: "parsing --last-response-ids JSON",
		},
		{
			name: "received decentralized offices",
			args: append([]string{"bluenext", "list-received"}, append(bluenextCommonReceivedFlags(), "--decentralized-offices-filters", "{")...),
			want: "parsing --decentralized-offices-filters JSON",
		},
		{
			name: "received document type",
			args: append([]string{"bluenext", "list-received"}, append(bluenextCommonReceivedFlags(), "--filter-invoice-document-type", "{")...),
			want: "parsing --filter-invoice-document-type JSON",
		},
		{
			name: "received format type",
			args: append([]string{"bluenext", "list-received"}, append(bluenextCommonReceivedFlags(), "--filter-invoice-format-type", "{")...),
			want: "parsing --filter-invoice-format-type JSON",
		},
		{
			name: "received last response",
			args: append([]string{"bluenext", "list-received"}, append(bluenextCommonReceivedFlags(), "--last-response-ids", "{")...),
			want: "parsing --last-response-ids JSON",
		},
		{
			name: "trashed decentralized offices",
			args: append([]string{"bluenext", "list-trashed"}, append(bluenextCommonTrashedFlags(), "--decentralized-offices-filters", "{")...),
			want: "parsing --decentralized-offices-filters JSON",
		},
		{
			name: "trashed document type",
			args: append([]string{"bluenext", "list-trashed"}, append(bluenextCommonTrashedFlags(), "--filter-invoice-document-type", "{")...),
			want: "parsing --filter-invoice-document-type JSON",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, cleanup := newBluenextTestServer(t, &bluenextMockHandler{t: t, respBody: `{"ok":true}`})
			defer cleanup()
			_, stderr, err := runBluenextCmd(t, append(tc.args, "--json", "--no-input")...)
			if err == nil {
				t.Fatalf("expected parse error")
			}
			combined := err.Error() + stderr
			if !strings.Contains(combined, tc.want) {
				t.Fatalf("error = %q, want %q", combined, tc.want)
			}
		})
	}
}

func TestBluenextEndpoints_APIErrors(t *testing.T) {
	cases := []struct {
		name string
		args []string
		path string
	}{
		{"get-by-id", []string{"bluenext", "get-by-id", "--id", "invoice-id", "--collection-id", "collection-id", "--media-id", "media-id"}, "/appportalsrv/api/bnx/appportal/edge/invoices-issued/getInvoiceIssuedById"},
		{"list", append([]string{"bluenext", "list"}, bluenextCommonIssuedFlags()...), "/appportalsrv/api/bnx/appportal/edge/invoices-issued/getInvoicesIssued"},
		{"list-cashdesks", []string{"bluenext", "list-cashdesks", "--type", "query-type", "--cash-desks", "query-cashdesks", "--id", "body-id"}, "/appportalsrv/api/bnx/appportal/edge/receipt/getLightCashDesks"},
		{"list-received", append([]string{"bluenext", "list-received"}, bluenextCommonReceivedFlags()...), "/appportalsrv/api/bnx/appportal/edge/invoices-received/getInvoicesReceived"},
		{"list-trashed", append([]string{"bluenext", "list-trashed"}, bluenextCommonTrashedFlags()...), "/appportalsrv/api/bnx/appportal/edge/invoices-trashed/getInvoicesTrashed"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := &bluenextMockHandler{t: t, wantPath: tc.path, wantMeth: "POST", respCode: http.StatusBadRequest, respBody: `{"error":"boom"}`}
			_, cleanup := newBluenextTestServer(t, h)
			defer cleanup()
			_, stderr, err := runBluenextCmd(t, append(tc.args, "--json", "--no-input")...)
			if err == nil {
				t.Fatalf("expected API error")
			}
			if !strings.Contains(err.Error()+stderr, "HTTP 400") {
				t.Fatalf("error = %v stderr=%s", err, stderr)
			}
		})
	}
}

func TestBluenextEndpoints_MissingEachRequiredFlag(t *testing.T) {
	cases := []struct {
		name     string
		fullArgs []string
		flags    []string
	}{
		{
			name:     "get-by-id",
			fullArgs: []string{"bluenext", "get-by-id", "--id", "invoice-id", "--collection-id", "collection-id", "--media-id", "media-id"},
			flags:    []string{"--id", "--collection-id", "--media-id"},
		},
		{
			name:     "list",
			fullArgs: append([]string{"bluenext", "list"}, bluenextCommonIssuedFlags()...),
			flags: []string{
				"--id",
				"--decentralized-offices-filters",
				"--filter-invoice-id",
				"--filter-invoice-type",
				"--filter-invoice-archived-state",
				"--filter-invoice-count-records",
				"--filter-invoice-document-type",
				"--filter-invoice-downloaded",
				"--filter-invoice-downloaded-value",
				"--filter-invoice-end-date",
				"--filter-invoice-export-grid-file",
				"--filter-invoice-final-state",
				"--filter-invoice-format-type",
				"--filter-invoice-only-b2-c",
				"--filter-invoice-seen",
				"--filter-invoice-seen-value",
				"--filter-invoice-sended",
				"--filter-invoice-start-date",
				"--filter-invoice-viewed",
				"--filter-invoice-viewed-value",
				"--info-params-grid-id",
				"--info-params-grid-type",
				"--info-params-grid-data-field",
				"--info-params-grid-order",
				"--info-params-grid-page",
				"--info-params-grid-size",
				"--init-value",
				"--last-response-ids",
				"--total",
			},
		},
		{
			name:     "list-cashdesks",
			fullArgs: []string{"bluenext", "list-cashdesks", "--type", "query-type", "--cash-desks", "query-cashdesks", "--id", "body-id"},
			flags:    []string{"--type", "--cash-desks", "--id"},
		},
		{
			name:     "list-received",
			fullArgs: append([]string{"bluenext", "list-received"}, bluenextCommonReceivedFlags()...),
			flags: []string{
				"--id",
				"--decentralized-offices-filters",
				"--filter-invoice-id",
				"--filter-invoice-type",
				"--filter-invoice-archived-state",
				"--filter-invoice-count-records",
				"--filter-invoice-document-type",
				"--filter-invoice-downloaded",
				"--filter-invoice-downloaded-value",
				"--filter-invoice-end-date",
				"--filter-invoice-export-grid-file",
				"--filter-invoice-format-type",
				"--filter-invoice-seen",
				"--filter-invoice-seen-value",
				"--filter-invoice-sended",
				"--filter-invoice-start-date",
				"--filter-invoice-viewed",
				"--filter-invoice-viewed-value",
				"--info-params-grid-id",
				"--info-params-grid-type",
				"--info-params-grid-data-field",
				"--info-params-grid-order",
				"--info-params-grid-page",
				"--info-params-grid-size",
				"--init-value",
				"--last-response-ids",
				"--total",
			},
		},
		{
			name:     "list-trashed",
			fullArgs: append([]string{"bluenext", "list-trashed"}, bluenextCommonTrashedFlags()...),
			flags: []string{
				"--type",
				"--invoices-trashed",
				"--total",
				"--id",
				"--decentralized-offices-filters",
				"--filter-invoice-id",
				"--filter-invoice-type",
				"--filter-invoice-document-type",
				"--filter-invoice-end-date",
				"--filter-invoice-export-grid-file",
				"--filter-invoice-sended",
				"--filter-invoice-start-date",
				"--filter-invoice-type-document",
				"--info-params-grid-id",
				"--info-params-grid-type",
				"--info-params-grid-data-field",
				"--info-params-grid-order",
				"--info-params-grid-page",
				"--info-params-grid-size",
				"--total-2",
			},
		},
	}

	for _, tc := range cases {
		for _, missing := range tc.flags {
			t.Run(tc.name+"/"+missing, func(t *testing.T) {
				args := append(withoutBluenextFlag(tc.fullArgs, missing), "--json", "--no-input")
				_, stderr, err := runBluenextCmd(t, args...)
				if err == nil {
					t.Fatalf("expected missing flag error for %s", missing)
				}
				want := strings.TrimPrefix(missing, "--")
				if !strings.Contains(err.Error()+stderr, want) {
					t.Fatalf("error = %v stderr=%s; want flag %s", err, stderr, want)
				}
			})
		}
	}
}

func TestBluenextEndpoints_InvalidStdinJSON(t *testing.T) {
	cases := []struct {
		name  string
		args  []string
		extra []string
	}{
		{"get-by-id", []string{"bluenext", "get-by-id"}, nil},
		{"list", []string{"bluenext", "list"}, nil},
		{"list-cashdesks", []string{"bluenext", "list-cashdesks"}, []string{"--type", "query-type", "--cash-desks", "query-cashdesks"}},
		{"list-received", []string{"bluenext", "list-received"}, nil},
		{"list-trashed", []string{"bluenext", "list-trashed"}, []string{"--type", "query-type", "--invoices-trashed", "query-trashed", "--total", "13"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, cleanup := newBluenextTestServer(t, &bluenextMockHandler{t: t, respBody: `{"ok":true}`})
			defer cleanup()
			restoreStdin := withStdin(t, `{`)
			defer restoreStdin()

			args := append([]string{}, tc.args...)
			args = append(args, tc.extra...)
			args = append(args, "--stdin", "--json", "--no-input")
			_, stderr, err := runBluenextCmd(t, args...)
			if err == nil {
				t.Fatalf("expected stdin parse error")
			}
			if !strings.Contains(err.Error()+stderr, "parsing stdin JSON") {
				t.Fatalf("error = %v stderr=%s", err, stderr)
			}
		})
	}
}

func TestBluenextEndpoints_OutputModes(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"get-by-id", []string{"bluenext", "get-by-id", "--id", "invoice-id", "--collection-id", "collection-id", "--media-id", "media-id"}},
		{"list", append([]string{"bluenext", "list"}, bluenextCommonIssuedFlags()...)},
		{"list-cashdesks", []string{"bluenext", "list-cashdesks", "--type", "query-type", "--cash-desks", "query-cashdesks", "--id", "body-id"}},
		{"list-received", append([]string{"bluenext", "list-received"}, bluenextCommonReceivedFlags()...)},
		{"list-trashed", append([]string{"bluenext", "list-trashed"}, bluenextCommonTrashedFlags()...)},
	}

	for _, tc := range cases {
		t.Run(tc.name+"/quiet", func(t *testing.T) {
			_, cleanup := newBluenextTestServer(t, &bluenextMockHandler{t: t, respBody: `{"ok":true,"invoiceId":"A"}`})
			defer cleanup()
			stdout, stderr, err := runBluenextCmd(t, append(tc.args, "--quiet", "--no-input")...)
			if err != nil {
				t.Fatalf("err = %v stderr=%s", err, stderr)
			}
			if stdout != "" {
				t.Fatalf("quiet stdout = %q", stdout)
			}
		})

		t.Run(tc.name+"/select", func(t *testing.T) {
			_, cleanup := newBluenextTestServer(t, &bluenextMockHandler{t: t, respBody: `{"ok":true,"invoiceId":"A"}`})
			defer cleanup()
			stdout, stderr, err := runBluenextCmd(t, append(tc.args, "--select", "invoiceId", "--json", "--no-input")...)
			if err != nil {
				t.Fatalf("err = %v stderr=%s", err, stderr)
			}
			if !strings.Contains(stdout, "invoiceId") || strings.Contains(stdout, `"ok"`) {
				t.Fatalf("select output not filtered as expected: %s", stdout)
			}
		})

		t.Run(tc.name+"/compact", func(t *testing.T) {
			_, cleanup := newBluenextTestServer(t, &bluenextMockHandler{t: t, respBody: `{"id":"A","title":"Doc","largeBlob":"drop"}`})
			defer cleanup()
			stdout, stderr, err := runBluenextCmd(t, append(tc.args, "--agent", "--json", "--no-input")...)
			if err != nil {
				t.Fatalf("err = %v stderr=%s", err, stderr)
			}
			if !strings.Contains(stdout, `"id"`) {
				t.Fatalf("compact output missing id: %s", stdout)
			}
		})

		t.Run(tc.name+"/plain", func(t *testing.T) {
			_, cleanup := newBluenextTestServer(t, &bluenextMockHandler{t: t, respBody: `[{"id":"A","name":"Documento"}]`})
			defer cleanup()
			stdout, stderr, err := runBluenextCmd(t, append(tc.args, "--plain", "--no-input")...)
			if err != nil {
				t.Fatalf("err = %v stderr=%s", err, stderr)
			}
			if !strings.Contains(stdout, "Documento") {
				t.Fatalf("plain output missing response body: %s", stdout)
			}
		})

		t.Run(tc.name+"/tty", func(t *testing.T) {
			defer withFakeBluenextTTY(t)()
			_, cleanup := newBluenextTestServer(t, &bluenextMockHandler{t: t, respBody: `[{"id":"A","name":"Documento"}]`})
			defer cleanup()
			_, stderr, err := runBluenextCmd(t, append(tc.args, "--no-input")...)
			if err != nil {
				t.Fatalf("err = %v stderr=%s", err, stderr)
			}
		})
	}
}

func TestBluenextEndpoints_WrappedTTYOutput(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"get-by-id", []string{"bluenext", "get-by-id", "--id", "invoice-id", "--collection-id", "collection-id", "--media-id", "media-id"}},
		{"list", append([]string{"bluenext", "list"}, bluenextCommonIssuedFlags()...)},
		{"list-cashdesks", []string{"bluenext", "list-cashdesks", "--type", "query-type", "--cash-desks", "query-cashdesks", "--id", "body-id"}},
		{"list-received", append([]string{"bluenext", "list-received"}, bluenextCommonReceivedFlags()...)},
		{"list-trashed", append([]string{"bluenext", "list-trashed"}, bluenextCommonTrashedFlags()...)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer withFakeBluenextTTY(t)()
			_, cleanup := newBluenextTestServer(t, &bluenextMockHandler{t: t, respBody: `{"data":[{"id":"A","name":"Documento"}]}`})
			defer cleanup()
			_, stderr, err := runBluenextCmd(t, append(tc.args, "--no-input")...)
			if err != nil {
				t.Fatalf("err = %v stderr=%s", err, stderr)
			}
		})
	}
}

func TestBluenextEndpoints_TTYObjectFallsBackToJSON(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"get-by-id", []string{"bluenext", "get-by-id", "--id", "invoice-id", "--collection-id", "collection-id", "--media-id", "media-id"}},
		{"list-cashdesks", []string{"bluenext", "list-cashdesks", "--type", "query-type", "--cash-desks", "query-cashdesks", "--id", "body-id"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer withFakeBluenextTTY(t)()
			_, cleanup := newBluenextTestServer(t, &bluenextMockHandler{t: t, respBody: `{"ok":true}`})
			defer cleanup()
			stdout, stderr, err := runBluenextCmd(t, append(tc.args, "--no-input")...)
			if err != nil {
				t.Fatalf("err = %v stderr=%s", err, stderr)
			}
			if !strings.Contains(stdout, `"ok": true`) {
				t.Fatalf("fallback raw JSON missing: %s", stdout)
			}
		})
	}
}

func TestBluenextEndpoints_TTYTableWriteErrorFallsBack(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"get-by-id", []string{"bluenext", "get-by-id", "--id", "invoice-id", "--collection-id", "collection-id", "--media-id", "media-id"}},
		{"list-cashdesks", []string{"bluenext", "list-cashdesks", "--type", "query-type", "--cash-desks", "query-cashdesks", "--id", "body-id"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer withFakeBluenextTTY(t)()
			_, cleanup := newBluenextTestServer(t, &bluenextMockHandler{t: t, respBody: `[{"id":"A","name":"Documento"}]`})
			defer cleanup()
			_, err := runBluenextCmdWithOutput(t, failingBluenextWriter{}, append(tc.args, "--no-input")...)
			if err == nil {
				t.Fatalf("expected writer error after table fallback")
			}
		})
	}
}

func TestBluenextEndpoints_TTYWrappedTableWriteErrorFallsBack(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"get-by-id", []string{"bluenext", "get-by-id", "--id", "invoice-id", "--collection-id", "collection-id", "--media-id", "media-id"}},
		{"list-cashdesks", []string{"bluenext", "list-cashdesks", "--type", "query-type", "--cash-desks", "query-cashdesks", "--id", "body-id"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer withFakeBluenextTTY(t)()
			_, cleanup := newBluenextTestServer(t, &bluenextMockHandler{t: t, respBody: `{"data":[{"id":"A","name":"Documento"}]}`})
			defer cleanup()
			_, err := runBluenextCmdWithOutput(t, failingBluenextWriter{}, append(tc.args, "--no-input")...)
			if err == nil {
				t.Fatalf("expected writer error after wrapped table fallback")
			}
		})
	}
}

func TestBluenextEndpoints_NewClientConfigError(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"get-by-id", []string{"bluenext", "get-by-id", "--id", "invoice-id", "--collection-id", "collection-id", "--media-id", "media-id"}},
		{"list", append([]string{"bluenext", "list"}, bluenextCommonIssuedFlags()...)},
		{"list-cashdesks", []string{"bluenext", "list-cashdesks", "--type", "query-type", "--cash-desks", "query-cashdesks", "--id", "body-id"}},
		{"list-received", append([]string{"bluenext", "list-received"}, bluenextCommonReceivedFlags()...)},
		{"list-trashed", append([]string{"bluenext", "list-trashed"}, bluenextCommonTrashedFlags()...)},
	}

	prevConfig, hadConfig := os.LookupEnv("BLUENEXT_CONFIG")
	t.Cleanup(func() {
		restoreEnv("BLUENEXT_CONFIG", prevConfig, hadConfig)
	})
	badConfig := filepath.Join(t.TempDir(), "bad.toml")
	if err := os.WriteFile(badConfig, []byte("not = [valid"), 0o600); err != nil {
		t.Fatalf("write bad config: %v", err)
	}
	if err := os.Setenv("BLUENEXT_CONFIG", badConfig); err != nil {
		t.Fatalf("set config env: %v", err)
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, stderr, err := runBluenextCmd(t, append(tc.args, "--json", "--no-input")...)
			if err == nil {
				t.Fatalf("expected config error")
			}
			if !strings.Contains(err.Error()+stderr, "config") {
				t.Fatalf("error = %v stderr=%s", err, stderr)
			}
		})
	}
}
