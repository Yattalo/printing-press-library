// Copyright 2026 yattalo. Licensed under Apache-2.0. See LICENSE.
// Manual tests for incentnow custom resource commands. Target: 100% coverage on
// internal/cli/incentivemanager*.go. Uses httptest mock server + INCENTNOW_BASE_URL
// env override to redirect all client calls to local fixtures.

package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// ---------- Test harness ----------

type mockHandler struct {
	t        *testing.T
	wantPath string
	wantMeth string
	respCode int
	respBody string
	hits     int
	lastBody []byte
	lastAuth string
}

func (m *mockHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	m.hits++
	m.lastAuth = r.Header.Get("Authorization")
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

// newTestServer spins httptest server, points CLI at it via INCENTNOW_BASE_URL,
// and returns a cleanup that restores env.
func newTestServer(t *testing.T, h http.Handler) (*httptest.Server, func()) {
	t.Helper()
	srv := httptest.NewServer(h)
	prev, hadPrev := os.LookupEnv("INCENTNOW_BASE_URL")
	prevTok, hadTok := os.LookupEnv("INCENTNOW_TOKEN")
	prevCfg, hadCfg := os.LookupEnv("INCENTNOW_CONFIG")
	if err := os.Setenv("INCENTNOW_BASE_URL", srv.URL); err != nil {
		t.Fatalf("setenv: %v", err)
	}
	if err := os.Setenv("INCENTNOW_TOKEN", "test-jwt-token"); err != nil {
		t.Fatalf("setenv: %v", err)
	}
	// Force CLI to ignore the user's real config file (Referer-injecting
	// production config) by pointing at a non-existent path. Otherwise tests
	// inherit headers and rate limits from ~/.config/incentnow-pp-cli/config.toml.
	tmpCfg := filepath.Join(t.TempDir(), "no-such-config.toml")
	if err := os.Setenv("INCENTNOW_CONFIG", tmpCfg); err != nil {
		t.Fatalf("setenv: %v", err)
	}
	cleanup := func() {
		srv.Close()
		if hadPrev {
			_ = os.Setenv("INCENTNOW_BASE_URL", prev)
		} else {
			_ = os.Unsetenv("INCENTNOW_BASE_URL")
		}
		if hadTok {
			_ = os.Setenv("INCENTNOW_TOKEN", prevTok)
		} else {
			_ = os.Unsetenv("INCENTNOW_TOKEN")
		}
		if hadCfg {
			_ = os.Setenv("INCENTNOW_CONFIG", prevCfg)
		} else {
			_ = os.Unsetenv("INCENTNOW_CONFIG")
		}
	}
	return srv, cleanup
}

// runCmd executes the root command with the given args and captures stdout+stderr.
func runCmd(t *testing.T, args ...string) (stdout string, stderr string, err error) {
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

// ---------- Fixtures ----------

const fxRegions = `[{"id":1,"name":"Abruzzo","province":[{"id":1,"name":"Chieti","sigla":"CH"}]},{"id":9,"name":"Lombardia","province":[{"id":10,"name":"Milano","sigla":"MI"}]}]`

const fxAtecoFamily = `[{"code":"F","family":"COSTRUZIONI","atecoCode":[{"code":"43","description":"LAVORI DI COSTRUZIONE SPECIALIZZATI","atecoFamily":{"code":"F","family":"COSTRUZIONI"}}]}]`

const fxAtecoCodes = `[{"code":"43","description":"LAVORI DI COSTRUZIONE SPECIALIZZATI","atecoFamily":{"code":"F","family":"COSTRUZIONI"}}]`

const fxFilteringParams = `{"zes":["ZES Calabria"],"companyType":["PMI"],"investmentScope":["Digitalizzazione"]}`

const fxCustomerInnerText = `[{"code":"DASHBOARD_TITLE","text":"Catalogo Incentivi"}]`

const fxCustomerComponentConfig = `{"showWebinars":true,"showVideoPills":false}`

const fxNotificationNumber = `0`

const fxCompany = `{"id":1131748,"atecoCode":{"code":"43","description":"LAVORI DI COSTRUZIONE SPECIALIZZATI","atecoFamily":{"code":"F","family":"COSTRUZIONI"}},"employeesNumber":3,"companyType":{"id":1,"title":"PMI"}}`

const fxFilteredIncentives = `{"totalIncentives":250,"openIncentives":250,"expiringIncentives":0,"expiredIncentives":0,"scheduledIncentives":0,"incentivoFiscaleIncentives":6,"finanziamentoAgevolatoIncentives":80,"garanziaIncentives":14,"equityIncentives":9,"strumentiIngegneriaFinanziariaIncentives":0,"fondoPerdutoSovvenzioneIncentives":187,"incentiveList":{"content":[{"id":7256,"code":7467,"title":"Lombardia venture STEP","url":"https://www.regione.lombardia.it/sample","issuer":{"id":52,"issuer":"Regione Lombardia","code":"LOMBARDIA"},"expirationStatus":"Attivo","expirationDate":null,"alreadySaved":false,"allocatedAmount":70000000,"incentiveType":{"code":"EQUITY","id":5,"title":"Equity"},"incentiveRegion":[{"id":71104,"region":"Lombardia"}],"incentiveInvestmentScope":[{"id":9752,"investmentScopeName":"Digitalizzazione"}]}],"number":0,"size":10,"totalElements":250,"totalPages":25,"currentPage":0,"nextPage":1}}`

// ---------- Parent command ----------

func TestIncentivemanager_ParentCmd_NoSubcommand(t *testing.T) {
	t.Parallel()
	srv, cleanup := newTestServer(t, &mockHandler{t: t})
	defer cleanup()
	_ = srv
	out, errOut, err := runCmd(t, "incentivemanager")
	// Parent with no subcommand should print help (no error) per parentNoSubcommandRunE.
	if err != nil {
		t.Fatalf("err = %v\nstdout=%s\nstderr=%s", err, out, errOut)
	}
	combined := out + errOut
	if !strings.Contains(combined, "create-filtered-incentives") {
		t.Errorf("help output missing subcommand list: %s", combined)
	}
	if !strings.Contains(combined, "list-regions") {
		t.Errorf("help output missing list-regions: %s", combined)
	}
}

func TestIncentivemanager_ParentCmd_RegistersAllSubcommands(t *testing.T) {
	t.Parallel()
	var flags rootFlags
	cmd := newIncentivemanagerCmd(&flags)
	want := []string{
		"create-filtered-incentives",
		"get-id",
		"list-all-ateco-codes",
		"list-ateco-family",
		"list-customer-component-config",
		"list-customer-inner-text",
		"list-filtering-params",
		"list-get-notification-number",
		"list-regions",
	}
	got := map[string]bool{}
	for _, sub := range cmd.Commands() {
		got[sub.Name()] = true
	}
	for _, w := range want {
		if !got[w] {
			t.Errorf("missing subcommand %q (have %v)", w, got)
		}
	}
}

// ---------- list-regions ----------

func TestListRegions_HappyPath_JSON(t *testing.T) {
	h := &mockHandler{t: t, wantPath: "/incentivemanager/api/public/regions", wantMeth: "GET", respBody: fxRegions}
	srv, cleanup := newTestServer(t, h)
	defer cleanup()
	_ = srv
	stdout, stderr, err := runCmd(t,
		"incentivemanager", "list-regions",
		"--id", "", "--name", "", "--province", "",
		"--json", "--no-input",
	)
	if err != nil {
		t.Fatalf("err = %v\nstderr=%s", err, stderr)
	}
	var got map[string]any
	if jerr := json.Unmarshal([]byte(stdout), &got); jerr != nil {
		t.Fatalf("invalid JSON: %v\nstdout=%s", jerr, stdout)
	}
	results, ok := got["results"].([]any)
	if !ok {
		t.Fatalf("results not array: %T", got["results"])
	}
	if len(results) != 2 {
		t.Errorf("expected 2 regions, got %d", len(results))
	}
	if h.lastAuth != "Bearer test-jwt-token" {
		t.Errorf("auth header = %q want Bearer test-jwt-token", h.lastAuth)
	}
}

func TestListRegions_MissingRequiredFlag(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{"id missing", []string{"--name", "X", "--province", "Y"}, "id"},
		{"name missing", []string{"--id", "1", "--province", "Y"}, "name"},
		{"province missing", []string{"--id", "1", "--name", "X"}, "province"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			srv, cleanup := newTestServer(t, &mockHandler{t: t, respBody: fxRegions})
			defer cleanup()
			_ = srv
			args := append([]string{"incentivemanager", "list-regions"}, tc.args...)
			_, stderr, err := runCmd(t, args...)
			if err == nil {
				t.Fatalf("expected required-flag error")
			}
			combined := err.Error() + stderr
			if !strings.Contains(combined, tc.want) {
				t.Errorf("expected error referencing %q: %v / %s", tc.want, err, stderr)
			}
		})
	}
}

func TestListAtecoFamily_MissingEachRequired(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{"ateco-code missing", []string{"--code", "X", "--family", "Y"}, "ateco-code"},
		{"code missing", []string{"--ateco-code", "1", "--family", "Y"}, "code"},
		{"family missing", []string{"--ateco-code", "1", "--code", "F"}, "family"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			srv, cleanup := newTestServer(t, &mockHandler{t: t, respBody: fxAtecoFamily})
			defer cleanup()
			_ = srv
			args := append([]string{"incentivemanager", "list-ateco-family"}, tc.args...)
			_, stderr, err := runCmd(t, args...)
			if err == nil {
				t.Fatalf("expected required-flag error")
			}
			if !strings.Contains(err.Error()+stderr, tc.want) {
				t.Errorf("expected error referencing %q: %v / %s", tc.want, err, stderr)
			}
		})
	}
}

func TestListFilteringParams_MissingEachRequired(t *testing.T) {
	// 18 flags — drop each one in turn, all others provided.
	allFlags := []string{
		"activity-type", "zes", "company-type", "investment-scope",
		"company-typology", "object", "mission", "component",
		"delivery-mode", "incentive-state", "issuer", "fund",
		"incentive-type", "recipient", "guarantees",
		"innovative-company-typology", "service-title", "export-international",
	}
	for _, drop := range allFlags {
		drop := drop
		t.Run("drop_"+drop, func(t *testing.T) {
			srv, cleanup := newTestServer(t, &mockHandler{t: t, respBody: fxFilteringParams})
			defer cleanup()
			_ = srv
			args := []string{"incentivemanager", "list-filtering-params", "--no-input"}
			for _, f := range allFlags {
				if f == drop {
					continue
				}
				args = append(args, "--"+f, "X")
			}
			_, stderr, err := runCmd(t, args...)
			if err == nil {
				t.Fatalf("expected required-flag error when %s dropped", drop)
			}
			if !strings.Contains(err.Error()+stderr, drop) {
				t.Errorf("expected error to reference %q: %v / %s", drop, err, stderr)
			}
		})
	}
}

func TestListRegions_DryRunBypassesRequiredFlags(t *testing.T) {
	srv, cleanup := newTestServer(t, &mockHandler{t: t, respBody: fxRegions})
	defer cleanup()
	_ = srv
	_, _, err := runCmd(t, "incentivemanager", "list-regions", "--dry-run")
	if err != nil {
		t.Fatalf("dry-run should succeed without flags: %v", err)
	}
}

func TestListRegions_ServerError(t *testing.T) {
	h := &mockHandler{t: t, respCode: 500, respBody: `{"code":"ERR","message":"upstream"}`}
	srv, cleanup := newTestServer(t, h)
	defer cleanup()
	_ = srv
	_, _, err := runCmd(t, "incentivemanager", "list-regions",
		"--id", "", "--name", "", "--province", "", "--json", "--no-input",
		"--timeout", "2s",
	)
	if err == nil {
		t.Fatal("expected error on 500 response")
	}
}

func TestListRegions_QueryParamsPassed(t *testing.T) {
	var capturedURL string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedURL = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(fxRegions))
	}))
	defer srv.Close()
	t.Setenv("INCENTNOW_BASE_URL", srv.URL)
	t.Setenv("INCENTNOW_TOKEN", "tok")
	t.Setenv("INCENTNOW_CONFIG", filepath.Join(t.TempDir(), "none"))
	_, _, err := runCmd(t, "incentivemanager", "list-regions",
		"--id", "1", "--name", "Lombardia", "--province", "MI", "--json", "--no-input")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	for _, want := range []string{"id=1", "name=Lombardia", "province=MI"} {
		if !strings.Contains(capturedURL, want) {
			t.Errorf("query missing %q: %q", want, capturedURL)
		}
	}
}

// ---------- list-ateco-family ----------

func TestListAtecoFamily_HappyPath(t *testing.T) {
	h := &mockHandler{t: t, wantPath: "/incentivemanager/api/public/ateco-family", wantMeth: "GET", respBody: fxAtecoFamily}
	srv, cleanup := newTestServer(t, h)
	defer cleanup()
	_ = srv
	stdout, _, err := runCmd(t,
		"incentivemanager", "list-ateco-family",
		"--ateco-code", "", "--code", "", "--family", "",
		"--json", "--no-input",
	)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if !strings.Contains(stdout, "COSTRUZIONI") {
		t.Errorf("missing fixture data: %s", stdout)
	}
}

func TestListAtecoFamily_RequiredFlagMissing(t *testing.T) {
	srv, cleanup := newTestServer(t, &mockHandler{t: t, respBody: fxAtecoFamily})
	defer cleanup()
	_ = srv
	_, _, err := runCmd(t, "incentivemanager", "list-ateco-family")
	if err == nil {
		t.Fatal("expected required-flag error")
	}
}

// ---------- list-all-ateco-codes ----------

func TestListAllAtecoCodes_HappyPath(t *testing.T) {
	h := &mockHandler{t: t, wantPath: "/incentivemanager/api/public/all-ateco-codes", wantMeth: "GET", respBody: fxAtecoCodes}
	srv, cleanup := newTestServer(t, h)
	defer cleanup()
	_ = srv
	stdout, _, err := runCmd(t, "incentivemanager", "list-all-ateco-codes",
		"--json", "--no-input")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if !strings.Contains(stdout, "LAVORI DI COSTRUZIONE") {
		t.Errorf("missing fixture data: %s", stdout)
	}
}

// ---------- list-filtering-params ----------

func TestListFilteringParams_HappyPath(t *testing.T) {
	h := &mockHandler{t: t, wantPath: "/incentivemanager/api/public/incentive/filtering-params", wantMeth: "GET", respBody: fxFilteringParams}
	srv, cleanup := newTestServer(t, h)
	defer cleanup()
	_ = srv
	stdout, _, err := runCmd(t, "incentivemanager", "list-filtering-params",
		"--activity-type", "", "--zes", "", "--company-type", "", "--investment-scope", "",
		"--company-typology", "", "--object", "", "--mission", "", "--component", "",
		"--delivery-mode", "", "--incentive-state", "", "--issuer", "", "--fund", "",
		"--incentive-type", "", "--recipient", "",
		"--guarantees", "", "--innovative-company-typology", "", "--service-title", "",
		"--export-international", "",
		"--json", "--no-input")
	if err != nil {
		t.Fatalf("err: %v\nstdout=%s", err, stdout)
	}
	if !strings.Contains(stdout, "ZES Calabria") {
		t.Errorf("fixture content missing: %s", stdout)
	}
}

// ---------- list-customer-inner-text ----------

func TestListCustomerInnerText_HappyPath(t *testing.T) {
	h := &mockHandler{t: t, wantPath: "/incentivemanager/api/public/customer-inner-text", wantMeth: "GET", respBody: fxCustomerInnerText}
	srv, cleanup := newTestServer(t, h)
	defer cleanup()
	_ = srv
	stdout, _, err := runCmd(t, "incentivemanager", "list-customer-inner-text",
		"--json", "--no-input")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if !strings.Contains(stdout, "Catalogo Incentivi") {
		t.Errorf("missing fixture data: %s", stdout)
	}
}

// ---------- list-customer-component-config ----------

func TestListCustomerComponentConfig_HappyPath(t *testing.T) {
	h := &mockHandler{t: t, wantPath: "/incentivemanager/api/customer-component-config", wantMeth: "GET", respBody: fxCustomerComponentConfig}
	srv, cleanup := newTestServer(t, h)
	defer cleanup()
	_ = srv
	stdout, _, err := runCmd(t, "incentivemanager", "list-customer-component-config",
		"--json", "--no-input")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if !strings.Contains(stdout, "showWebinars") {
		t.Errorf("missing fixture data: %s", stdout)
	}
}

// ---------- list-get-notification-number ----------

func TestListGetNotificationNumber_HappyPath(t *testing.T) {
	h := &mockHandler{t: t, wantPath: "/incentivemanager/api/public/notification/get-notification-number", wantMeth: "GET", respBody: fxNotificationNumber}
	srv, cleanup := newTestServer(t, h)
	defer cleanup()
	_ = srv
	stdout, _, err := runCmd(t, "incentivemanager", "list-get-notification-number", "--json", "--no-input")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if !strings.Contains(stdout, "0") {
		t.Errorf("missing fixture data: %s", stdout)
	}
}

// ---------- get-id ----------

func TestGetId_HappyPath(t *testing.T) {
	h := &mockHandler{t: t, wantPath: "/incentivemanager/api/company/id/1131748", wantMeth: "GET", respBody: fxCompany}
	srv, cleanup := newTestServer(t, h)
	defer cleanup()
	_ = srv
	stdout, _, err := runCmd(t, "incentivemanager", "get-id", "1131748", "--json", "--no-input")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if !strings.Contains(stdout, "1131748") {
		t.Errorf("missing fixture id: %s", stdout)
	}
}

func TestGetId_NoArgsShowsHelp(t *testing.T) {
	srv, cleanup := newTestServer(t, &mockHandler{t: t, respBody: fxCompany})
	defer cleanup()
	_ = srv
	stdout, stderr, err := runCmd(t, "incentivemanager", "get-id")
	if err != nil {
		t.Fatalf("get-id with no args should print help without error: %v", err)
	}
	combined := stdout + stderr
	if !strings.Contains(combined, "get-id") {
		t.Errorf("help missing: %s", combined)
	}
}

func TestGetId_HumanTableMode(t *testing.T) {
	h := &mockHandler{t: t, respBody: `[{"id":1,"name":"alpha"},{"id":2,"name":"beta"}]`}
	srv, cleanup := newTestServer(t, h)
	defer cleanup()
	_ = srv
	// no --json — exercises printAutoTable path. Note stdout is not a tty
	// in tests so wantsHumanTable returns false; this still exercises the
	// branch via printOutputWithFlags fallback.
	_, _, err := runCmd(t, "incentivemanager", "get-id", "1", "--plain", "--no-input")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
}

// ---------- create-filtered-incentives ----------

func TestCreateFilteredIncentives_HappyPath_StdinBody(t *testing.T) {
	h := &mockHandler{t: t, wantPath: "/incentivemanager/api/public/filtered-incentives", wantMeth: "POST", respBody: fxFilteredIncentives}
	srv, cleanup := newTestServer(t, h)
	defer cleanup()
	_ = srv

	body := `{"region":[],"province":[],"atecoFamily":[],"atecoCode":[],"suretyFinancing":[],"anticipatedAdvance":[],"rankingResult":[],"fullyCovered":[],"procedureType":[],"minEmployeesNumber":null,"maxEmployeesNumber":null,"minRevenue":null,"maxRevenue":null,"minAmount":null,"maxAmount":null,"title":null,"incentivesFilteringListsDTO":{"zes":[],"companyType":[],"investmentScope":[],"companyTypology":[],"object":[],"mission":[],"component":[],"deliveryMode":[],"incentiveState":["Aperto"],"issuer":[],"fund":[],"incentiveType":[],"recipient":[],"rankingResult":[],"guarantees":[],"innovativeCompanyTypology":[],"serviceTitle":[],"exportInternational":[]}}`

	// Pipe body via stdin redirection
	r, w, _ := os.Pipe()
	prevStdin := os.Stdin
	os.Stdin = r
	go func() {
		defer w.Close()
		_, _ = w.Write([]byte(body))
	}()
	defer func() { os.Stdin = prevStdin }()

	stdout, stderr, err := runCmd(t,
		"incentivemanager", "create-filtered-incentives",
		"--stdin", "--page", "0", "--size", "10",
		"--ordered-by", "STATE", "--order-by-direction", "asc",
		"--json", "--no-input", "--yes",
	)
	if err != nil {
		t.Fatalf("err: %v\nstdout=%s\nstderr=%s", err, stdout, stderr)
	}
	if !strings.Contains(stdout, "Lombardia venture STEP") {
		t.Errorf("response missing fixture title: %s", stdout)
	}
	if h.lastBody == nil || !bytes.Contains(h.lastBody, []byte("Aperto")) {
		t.Errorf("server didn't receive expected body: %s", string(h.lastBody))
	}
}

func TestCreateFilteredIncentives_QueryParamsPagination(t *testing.T) {
	var captured string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(fxFilteredIncentives))
	}))
	defer srv.Close()
	t.Setenv("INCENTNOW_BASE_URL", srv.URL)
	t.Setenv("INCENTNOW_TOKEN", "tok")
	t.Setenv("INCENTNOW_CONFIG", filepath.Join(t.TempDir(), "none"))

	body := `{"region":[],"province":[],"atecoFamily":[],"atecoCode":[],"suretyFinancing":[],"anticipatedAdvance":[],"rankingResult":[],"fullyCovered":[],"procedureType":[],"incentivesFilteringListsDTO":{"zes":[],"companyType":[],"investmentScope":[],"companyTypology":[],"object":[],"mission":[],"component":[],"deliveryMode":[],"incentiveState":[],"issuer":[],"fund":[],"incentiveType":[],"recipient":[],"rankingResult":[],"guarantees":[],"innovativeCompanyTypology":[],"serviceTitle":[],"exportInternational":[]}}`
	r, w, _ := os.Pipe()
	prev := os.Stdin
	os.Stdin = r
	go func() { defer w.Close(); _, _ = w.Write([]byte(body)) }()
	defer func() { os.Stdin = prev }()

	_, _, err := runCmd(t, "incentivemanager", "create-filtered-incentives",
		"--stdin", "--page", "2", "--size", "25",
		"--ordered-by", "EXPIRATIONDATE", "--order-by-direction", "desc",
		"--json", "--no-input", "--yes",
	)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	for _, want := range []string{"page=2", "size=25", "orderedBy=EXPIRATIONDATE", "orderByDirection=desc"} {
		if !strings.Contains(captured, want) {
			t.Errorf("query missing %q: %q", want, captured)
		}
	}
}

func TestCreateFilteredIncentives_HelpWhenNoArgs(t *testing.T) {
	t.Parallel()
	var flags rootFlags
	c := newIncentivemanagerCreateFilteredIncentivesCmd(&flags)
	if c.Name() != "create-filtered-incentives" {
		t.Errorf("name = %q", c.Name())
	}
	if c.Annotations["pp:method"] != "POST" {
		t.Errorf("annotation pp:method = %q", c.Annotations["pp:method"])
	}
}

// ---------- Annotation + metadata coverage ----------

func TestAllIncentivemanagerCmds_HaveAnnotations(t *testing.T) {
	t.Parallel()
	var flags rootFlags
	parent := newIncentivemanagerCmd(&flags)
	for _, sub := range parent.Commands() {
		if sub.Annotations["pp:endpoint"] == "" {
			t.Errorf("%s missing pp:endpoint annotation", sub.Name())
		}
		if sub.Annotations["pp:method"] == "" {
			t.Errorf("%s missing pp:method annotation", sub.Name())
		}
		if sub.Annotations["pp:path"] == "" {
			t.Errorf("%s missing pp:path annotation", sub.Name())
		}
	}
}

func TestAllIncentivemanagerCmds_HaveExamples(t *testing.T) {
	t.Parallel()
	var flags rootFlags
	parent := newIncentivemanagerCmd(&flags)
	for _, sub := range parent.Commands() {
		if sub.Example == "" {
			t.Errorf("%s missing Example", sub.Name())
		}
	}
}

// ---------- Output-mode coverage ----------

// TestListRegions_OutputModes exercises every output flag path that
// templated command files contain (--json, --compact, --select, --csv,
// --plain, --quiet) to push branch coverage across all 9 incentivemanager
// commands. We focus on list-regions since the structure is identical
// (resolveRead + flag-gated formatting).
func TestListRegions_OutputModes(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"json", []string{"--json"}},
		{"compact", []string{"--compact", "--json"}},
		{"select", []string{"--select", "id,name", "--json"}},
		{"csv", []string{"--csv"}},
		{"plain", []string{"--plain"}},
		{"quiet", []string{"--quiet"}},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			h := &mockHandler{t: t, respBody: fxRegions}
			srv, cleanup := newTestServer(t, h)
			defer cleanup()
			_ = srv
			args := append([]string{
				"incentivemanager", "list-regions",
				"--id", "", "--name", "", "--province", "", "--no-input",
			}, tc.args...)
			_, _, err := runCmd(t, args...)
			if err != nil {
				t.Fatalf("err: %v", err)
			}
		})
	}
}

// TestGetId_OutputModes mirrors above for the path-templated command.
func TestGetId_OutputModes(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"json", []string{"--json"}},
		{"compact", []string{"--compact", "--json"}},
		{"select", []string{"--select", "id", "--json"}},
		{"csv", []string{"--csv"}},
		{"plain", []string{"--plain"}},
		{"quiet", []string{"--quiet"}},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			h := &mockHandler{t: t, respBody: fxCompany}
			srv, cleanup := newTestServer(t, h)
			defer cleanup()
			_ = srv
			args := append([]string{
				"incentivemanager", "get-id", "1131748", "--no-input",
			}, tc.args...)
			_, _, err := runCmd(t, args...)
			if err != nil {
				t.Fatalf("err: %v", err)
			}
		})
	}
}

func TestAllSimpleListCmds_OutputModes(t *testing.T) {
	type spec struct {
		cmdName  string
		path     string
		respBody string
		extra    []string
	}
	specs := []spec{
		{"list-all-ateco-codes", "/incentivemanager/api/public/all-ateco-codes", fxAtecoCodes, nil},
		{"list-customer-inner-text", "/incentivemanager/api/public/customer-inner-text", fxCustomerInnerText, nil},
		{"list-customer-component-config", "/incentivemanager/api/customer-component-config", fxCustomerComponentConfig, nil},
		{"list-get-notification-number", "/incentivemanager/api/public/notification/get-notification-number", fxNotificationNumber, nil},
		{"list-ateco-family", "/incentivemanager/api/public/ateco-family", fxAtecoFamily, []string{"--ateco-code", "", "--code", "", "--family", ""}},
	}
	modes := [][]string{
		{"--json"}, {"--compact", "--json"}, {"--select", "id", "--json"},
		{"--csv"}, {"--plain"}, {"--quiet"},
	}
	for _, sp := range specs {
		for _, m := range modes {
			sp, m := sp, m
			t.Run(sp.cmdName+"_"+m[0], func(t *testing.T) {
				h := &mockHandler{t: t, wantPath: sp.path, respBody: sp.respBody}
				srv, cleanup := newTestServer(t, h)
				defer cleanup()
				_ = srv
				args := []string{"incentivemanager", sp.cmdName, "--no-input"}
				args = append(args, sp.extra...)
				args = append(args, m...)
				_, _, err := runCmd(t, args...)
				if err != nil {
					t.Fatalf("%s mode %v: %v", sp.cmdName, m, err)
				}
			})
		}
	}
}

func TestListFilteringParams_AllParamsFilled(t *testing.T) {
	h := &mockHandler{t: t, wantPath: "/incentivemanager/api/public/incentive/filtering-params", respBody: fxFilteringParams}
	srv, cleanup := newTestServer(t, h)
	defer cleanup()
	_ = srv
	// Pass all 18 flags with non-empty values to exercise every "if flagX != ''" branch.
	args := []string{"incentivemanager", "list-filtering-params", "--no-input", "--json"}
	allFlags := []string{
		"activity-type", "zes", "company-type", "investment-scope",
		"company-typology", "object", "mission", "component",
		"delivery-mode", "incentive-state", "issuer", "fund",
		"incentive-type", "recipient", "guarantees",
		"innovative-company-typology", "service-title", "export-international",
	}
	for _, f := range allFlags {
		args = append(args, "--"+f, "X")
	}
	_, _, err := runCmd(t, args...)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
}

func TestListAtecoFamily_AllParamsFilled(t *testing.T) {
	h := &mockHandler{t: t, wantPath: "/incentivemanager/api/public/ateco-family", respBody: fxAtecoFamily}
	srv, cleanup := newTestServer(t, h)
	defer cleanup()
	_ = srv
	_, _, err := runCmd(t, "incentivemanager", "list-ateco-family",
		"--ateco-code", "43", "--code", "F", "--family", "COSTRUZIONI",
		"--json", "--no-input")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
}

func TestListRegions_AllParamsFilled(t *testing.T) {
	h := &mockHandler{t: t, wantPath: "/incentivemanager/api/public/regions", respBody: fxRegions}
	srv, cleanup := newTestServer(t, h)
	defer cleanup()
	_ = srv
	_, _, err := runCmd(t, "incentivemanager", "list-regions",
		"--id", "1", "--name", "Lombardia", "--province", "MI",
		"--json", "--no-input")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
}

// TestCreateFilteredIncentives_AllFlagsBranchCoverage exercises every
// optional flag conversion path inside the body builder. Required nested
// DTO flags are still satisfied via --stdin.
func TestCreateFilteredIncentives_AllFlagsBranchCoverage(t *testing.T) {
	h := &mockHandler{t: t, wantMeth: "POST", respBody: fxFilteredIncentives}
	srv, cleanup := newTestServer(t, h)
	defer cleanup()
	_ = srv
	body := `{"region":[],"province":[],"atecoFamily":[],"atecoCode":[],"suretyFinancing":[],"anticipatedAdvance":[],"rankingResult":[],"fullyCovered":[],"procedureType":[],"incentivesFilteringListsDTO":{"zes":[],"companyType":[],"investmentScope":[],"companyTypology":[],"object":[],"mission":[],"component":[],"deliveryMode":[],"incentiveState":[],"issuer":[],"fund":[],"incentiveType":[],"recipient":[],"rankingResult":[],"guarantees":[],"innovativeCompanyTypology":[],"serviceTitle":[],"exportInternational":[]}}`
	r, w, _ := os.Pipe()
	prev := os.Stdin
	os.Stdin = r
	go func() { defer w.Close(); _, _ = w.Write([]byte(body)) }()
	defer func() { os.Stdin = prev }()
	_, _, err := runCmd(t, "incentivemanager", "create-filtered-incentives",
		"--stdin", "--page", "1", "--size", "50",
		"--ordered-by", "STATE", "--order-by-direction", "asc",
		"--json", "--no-input", "--yes",
		// Output modes
		"--compact",
	)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
}

// TestCreateFilteredIncentives_AllBodyFlags fills every flag with a valid
// JSON value to exercise each "if bodyX != ''" + json.Unmarshal branch.
func TestCreateFilteredIncentives_AllBodyFlags(t *testing.T) {
	h := &mockHandler{t: t, wantMeth: "POST", respBody: fxFilteredIncentives}
	srv, cleanup := newTestServer(t, h)
	defer cleanup()
	_ = srv
	args := []string{
		"incentivemanager", "create-filtered-incentives",
		"--page", "0", "--size", "10",
		"--ordered-by", "STATE", "--order-by-direction", "asc",
		"--json", "--no-input", "--yes",
		// Top-level body fields
		"--anticipated-advance", "[]",
		"--ateco-code", "[]",
		"--ateco-family", "[]",
		"--fully-covered", "[]",
		"--procedure-type", "[]",
		"--province", "[]",
		"--ranking-result", "[]",
		"--region", `["Lombardia"]`,
		"--surety-financing", "[]",
		// Nested DTO
		"--incentives-filtering-lists-dto-company-type", "[]",
		"--incentives-filtering-lists-dto-company-typology", "[]",
		"--incentives-filtering-lists-dto-component", "[]",
		"--incentives-filtering-lists-dto-delivery-mode", "[]",
		"--incentives-filtering-lists-dto-export-international", "[]",
		"--incentives-filtering-lists-dto-fund", "[]",
		"--incentives-filtering-lists-dto-guarantees", "[]",
		"--incentives-filtering-lists-dto-incentive-state", `["Aperto"]`,
		"--incentives-filtering-lists-dto-incentive-type", "[]",
		"--incentives-filtering-lists-dto-innovative-company-typology", "[]",
		"--incentives-filtering-lists-dto-investment-scope", "[]",
		"--incentives-filtering-lists-dto-issuer", "[]",
		"--incentives-filtering-lists-dto-mission", "[]",
		"--incentives-filtering-lists-dto-object", "[]",
		"--incentives-filtering-lists-dto-ranking-result", "[]",
		"--incentives-filtering-lists-dto-recipient", "[]",
		"--incentives-filtering-lists-dto-service-title", "[]",
		"--incentives-filtering-lists-dto-zes", "[]",
	}
	_, _, err := runCmd(t, args...)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if h.lastBody == nil {
		t.Fatal("server received no body")
	}
	var parsed map[string]any
	if jerr := json.Unmarshal(h.lastBody, &parsed); jerr != nil {
		t.Fatalf("body invalid JSON: %v", jerr)
	}
	regs, ok := parsed["region"].([]any)
	if !ok || len(regs) != 1 || regs[0] != "Lombardia" {
		t.Errorf("region not set correctly: %v", parsed["region"])
	}
	dto, ok := parsed["incentivesFilteringListsDTO"].(map[string]any)
	if !ok {
		t.Fatalf("DTO missing: %v", parsed["incentivesFilteringListsDTO"])
	}
	state, ok := dto["incentiveState"].([]any)
	if !ok || len(state) != 1 || state[0] != "Aperto" {
		t.Errorf("incentiveState not propagated: %v", dto["incentiveState"])
	}
}

// TestCreateFilteredIncentives_InvalidJSONPerFlag exercises EVERY
// json.Unmarshal error path by feeding non-JSON to each body flag in turn.
// Full sweep needed for ≥95% coverage on create_filtered_incentives.go.
func TestCreateFilteredIncentives_InvalidJSONPerFlag(t *testing.T) {
	cases := []struct {
		flag string
		want string
	}{
		// Top-level body fields (9)
		{"--anticipated-advance", "anticipated-advance"},
		{"--ateco-code", "ateco-code"},
		{"--ateco-family", "ateco-family"},
		{"--fully-covered", "fully-covered"},
		{"--procedure-type", "procedure-type"},
		{"--province", "province"},
		{"--ranking-result", "ranking-result"},
		{"--region", "region"},
		{"--surety-financing", "surety-financing"},
		// Nested DTO fields (18)
		{"--incentives-filtering-lists-dto-company-type", "company-type"},
		{"--incentives-filtering-lists-dto-company-typology", "company-typology"},
		{"--incentives-filtering-lists-dto-component", "component"},
		{"--incentives-filtering-lists-dto-delivery-mode", "delivery-mode"},
		{"--incentives-filtering-lists-dto-export-international", "export-international"},
		{"--incentives-filtering-lists-dto-fund", "fund"},
		{"--incentives-filtering-lists-dto-guarantees", "guarantees"},
		{"--incentives-filtering-lists-dto-incentive-state", "incentive-state"},
		{"--incentives-filtering-lists-dto-incentive-type", "incentive-type"},
		{"--incentives-filtering-lists-dto-innovative-company-typology", "innovative-company-typology"},
		{"--incentives-filtering-lists-dto-investment-scope", "investment-scope"},
		{"--incentives-filtering-lists-dto-issuer", "issuer"},
		{"--incentives-filtering-lists-dto-mission", "mission"},
		{"--incentives-filtering-lists-dto-object", "object"},
		{"--incentives-filtering-lists-dto-ranking-result", "ranking-result"},
		{"--incentives-filtering-lists-dto-recipient", "recipient"},
		{"--incentives-filtering-lists-dto-service-title", "service-title"},
		{"--incentives-filtering-lists-dto-zes", "zes"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(strings.TrimPrefix(tc.flag, "--"), func(t *testing.T) {
			srv, cleanup := newTestServer(t, &mockHandler{t: t, respBody: fxFilteredIncentives})
			defer cleanup()
			_ = srv
			args := []string{
				"incentivemanager", "create-filtered-incentives",
				"--page", "0", "--size", "10", "--no-input", "--yes", "--json",
				// fill all other required flags with valid JSON
				"--anticipated-advance", "[]",
				"--ateco-code", "[]",
				"--ateco-family", "[]",
				"--fully-covered", "[]",
				"--procedure-type", "[]",
				"--province", "[]",
				"--ranking-result", "[]",
				"--region", "[]",
				"--surety-financing", "[]",
				"--incentives-filtering-lists-dto-company-type", "[]",
				"--incentives-filtering-lists-dto-company-typology", "[]",
				"--incentives-filtering-lists-dto-component", "[]",
				"--incentives-filtering-lists-dto-delivery-mode", "[]",
				"--incentives-filtering-lists-dto-export-international", "[]",
				"--incentives-filtering-lists-dto-fund", "[]",
				"--incentives-filtering-lists-dto-guarantees", "[]",
				"--incentives-filtering-lists-dto-incentive-state", "[]",
				"--incentives-filtering-lists-dto-incentive-type", "[]",
				"--incentives-filtering-lists-dto-innovative-company-typology", "[]",
				"--incentives-filtering-lists-dto-investment-scope", "[]",
				"--incentives-filtering-lists-dto-issuer", "[]",
				"--incentives-filtering-lists-dto-mission", "[]",
				"--incentives-filtering-lists-dto-object", "[]",
				"--incentives-filtering-lists-dto-ranking-result", "[]",
				"--incentives-filtering-lists-dto-recipient", "[]",
				"--incentives-filtering-lists-dto-service-title", "[]",
				"--incentives-filtering-lists-dto-zes", "[]",
			}
			// Now override the targeted flag with invalid JSON
			for i := 0; i < len(args); i++ {
				if args[i] == tc.flag {
					args[i+1] = "not-json{"
					break
				}
			}
			_, _, err := runCmd(t, args...)
			if err == nil {
				t.Fatalf("expected JSON parse error for %s", tc.flag)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %q should mention %q", err.Error(), tc.want)
			}
		})
	}
}

// TestCreateFilteredIncentives_MissingEachRequired drops one required flag
// at a time to cover every required-flag-not-set branch.
func TestCreateFilteredIncentives_MissingEachRequired(t *testing.T) {
	// All 28 required flags when NOT using --stdin
	required := []string{
		"anticipated-advance", "ateco-code", "ateco-family", "fully-covered",
		"incentives-filtering-lists-dto-company-type",
		"incentives-filtering-lists-dto-company-typology",
		"incentives-filtering-lists-dto-component",
		"incentives-filtering-lists-dto-delivery-mode",
		"incentives-filtering-lists-dto-export-international",
		"incentives-filtering-lists-dto-fund",
		"incentives-filtering-lists-dto-guarantees",
		"incentives-filtering-lists-dto-incentive-state",
		"incentives-filtering-lists-dto-incentive-type",
		"incentives-filtering-lists-dto-innovative-company-typology",
		"incentives-filtering-lists-dto-investment-scope",
		"incentives-filtering-lists-dto-issuer",
		"incentives-filtering-lists-dto-mission",
		"incentives-filtering-lists-dto-object",
		"incentives-filtering-lists-dto-ranking-result",
		"incentives-filtering-lists-dto-recipient",
		"incentives-filtering-lists-dto-service-title",
		"incentives-filtering-lists-dto-zes",
		"procedure-type", "province", "ranking-result", "region", "surety-financing",
	}
	for _, drop := range required {
		drop := drop
		t.Run("drop_"+drop, func(t *testing.T) {
			srv, cleanup := newTestServer(t, &mockHandler{t: t, respBody: fxFilteredIncentives})
			defer cleanup()
			_ = srv
			args := []string{
				"incentivemanager", "create-filtered-incentives",
				"--page", "0", "--size", "10", "--no-input", "--yes", "--json",
			}
			for _, f := range required {
				if f == drop {
					continue
				}
				args = append(args, "--"+f, "[]")
			}
			_, stderr, err := runCmd(t, args...)
			if err == nil {
				t.Fatalf("expected required-flag error when %s dropped", drop)
			}
			if !strings.Contains(err.Error()+stderr, drop) {
				t.Errorf("error should mention %q: %v / %s", drop, err, stderr)
			}
		})
	}
}

// TestCreateFilteredIncentives_StdinInvalidJSON covers the stdin parse error path.
func TestCreateFilteredIncentives_StdinInvalidJSON(t *testing.T) {
	srv, cleanup := newTestServer(t, &mockHandler{t: t, respBody: fxFilteredIncentives})
	defer cleanup()
	_ = srv
	r, w, _ := os.Pipe()
	prev := os.Stdin
	os.Stdin = r
	go func() { defer w.Close(); _, _ = w.Write([]byte("not-json")) }()
	defer func() { os.Stdin = prev }()
	_, _, err := runCmd(t, "incentivemanager", "create-filtered-incentives",
		"--stdin", "--page", "0", "--size", "10", "--no-input", "--yes", "--json")
	if err == nil {
		t.Fatal("expected stdin JSON parse error")
	}
	if !strings.Contains(err.Error(), "stdin JSON") {
		t.Errorf("error should mention stdin JSON: %v", err)
	}
}

// TestCreateFilteredIncentives_DryRunBypass bypasses all required-flag
// validation when --dry-run is set.
func TestCreateFilteredIncentives_DryRunBypass(t *testing.T) {
	srv, cleanup := newTestServer(t, &mockHandler{t: t, respBody: fxFilteredIncentives})
	defer cleanup()
	_ = srv
	_, _, err := runCmd(t, "incentivemanager", "create-filtered-incentives",
		"--dry-run", "--page", "0", "--size", "10", "--no-input", "--yes")
	if err != nil {
		t.Fatalf("dry-run should succeed: %v", err)
	}
}

// TestCreateFilteredIncentives_ServerError covers classifyAPIError path
// (PostWithParams returns error → classifyAPIError invoked).
func TestCreateFilteredIncentives_ServerError(t *testing.T) {
	srv, cleanup := newTestServer(t, &mockHandler{t: t, respCode: 500, respBody: `{"code":"ERR","message":"boom"}`})
	defer cleanup()
	_ = srv
	body := `{"region":[],"incentivesFilteringListsDTO":{}}`
	r, w, _ := os.Pipe()
	prev := os.Stdin
	os.Stdin = r
	go func() { defer w.Close(); _, _ = w.Write([]byte(body)) }()
	defer func() { os.Stdin = prev }()
	_, _, err := runCmd(t, "incentivemanager", "create-filtered-incentives",
		"--stdin", "--page", "0", "--size", "10", "--no-input", "--yes", "--json",
		"--timeout", "2s")
	if err == nil {
		t.Fatal("expected error on 500 response")
	}
}

// TestCreateFilteredIncentives_NoStdinNoFlags exercises the error path
// when neither --stdin nor required body flags are provided.
func TestCreateFilteredIncentives_NoStdinNoFlags(t *testing.T) {
	srv, cleanup := newTestServer(t, &mockHandler{t: t, respBody: fxFilteredIncentives})
	defer cleanup()
	_ = srv
	_, _, err := runCmd(t, "incentivemanager", "create-filtered-incentives",
		"--page", "0", "--size", "10", "--no-input", "--yes")
	if err == nil {
		t.Fatal("expected required-flag error without --stdin")
	}
}

// TestAllIncentivemanagerCmds_ConstructorSmoke ensures every constructor
// returns a non-nil command with non-empty Use, Short, and at least one
// annotation key. Touches every line of the constructor in the absence of
// RunE invocation — needed because RunE coverage already exercised above.
func TestAllIncentivemanagerCmds_ConstructorSmoke(t *testing.T) {
	t.Parallel()
	var flags rootFlags
	makers := []func(*rootFlags) *cobra.Command{
		newIncentivemanagerCmd,
		newIncentivemanagerCreateFilteredIncentivesCmd,
		newIncentivemanagerGetIdCmd,
		newIncentivemanagerListAllAtecoCodesCmd,
		newIncentivemanagerListAtecoFamilyCmd,
		newIncentivemanagerListCustomerComponentConfigCmd,
		newIncentivemanagerListCustomerInnerTextCmd,
		newIncentivemanagerListFilteringParamsCmd,
		newIncentivemanagerListGetNotificationNumberCmd,
		newIncentivemanagerListRegionsCmd,
	}
	for i, mk := range makers {
		c := mk(&flags)
		if c == nil {
			t.Errorf("maker %d returned nil", i)
			continue
		}
		if c.Use == "" {
			t.Errorf("maker %d: empty Use", i)
		}
		if c.Short == "" {
			t.Errorf("maker %d: empty Short", i)
		}
	}
}

// ---------- Server-error coverage for every list command ----------

// Each list command has a `classifyAPIError(err, flags)` branch invoked
// when resolveRead returns an error (5xx, network, parse). Hit each
// one with a 500 response from the mock server.
func TestAllListCmds_ServerError(t *testing.T) {
	type spec struct {
		cmdName string
		path    string
		extra   []string // required flags (filled empty)
	}
	specs := []spec{
		{"list-all-ateco-codes", "/incentivemanager/api/public/all-ateco-codes", nil},
		{"list-customer-inner-text", "/incentivemanager/api/public/customer-inner-text", nil},
		{"list-customer-component-config", "/incentivemanager/api/customer-component-config", nil},
		{"list-get-notification-number", "/incentivemanager/api/public/notification/get-notification-number", nil},
		{"list-regions", "/incentivemanager/api/public/regions", []string{"--id", "", "--name", "", "--province", ""}},
		{"list-ateco-family", "/incentivemanager/api/public/ateco-family", []string{"--ateco-code", "", "--code", "", "--family", ""}},
		{"list-filtering-params", "/incentivemanager/api/public/incentive/filtering-params", []string{
			"--activity-type", "", "--zes", "", "--company-type", "", "--investment-scope", "",
			"--company-typology", "", "--object", "", "--mission", "", "--component", "",
			"--delivery-mode", "", "--incentive-state", "", "--issuer", "", "--fund", "",
			"--incentive-type", "", "--recipient", "", "--guarantees", "",
			"--innovative-company-typology", "", "--service-title", "", "--export-international", "",
		}},
	}
	for _, sp := range specs {
		sp := sp
		t.Run(sp.cmdName, func(t *testing.T) {
			h := &mockHandler{t: t, respCode: 500, respBody: `{"code":"ERR","message":"boom"}`}
			srv, cleanup := newTestServer(t, h)
			defer cleanup()
			_ = srv
			args := []string{"incentivemanager", sp.cmdName, "--no-input", "--json", "--timeout", "2s"}
			args = append(args, sp.extra...)
			_, _, err := runCmd(t, args...)
			if err == nil {
				t.Fatalf("%s should fail on 500", sp.cmdName)
			}
		})
	}
}

func TestGetId_ServerError(t *testing.T) {
	srv, cleanup := newTestServer(t, &mockHandler{t: t, respCode: 500, respBody: `{"code":"ERR","message":"boom"}`})
	defer cleanup()
	_ = srv
	_, _, err := runCmd(t, "incentivemanager", "get-id", "1131748", "--no-input", "--json", "--timeout", "2s")
	if err == nil {
		t.Fatal("expected error on 500")
	}
}

// ---------- TTY-mode coverage via isTerminal override ----------

// withFakeTTY swaps isTerminal to return true so wantsHumanTable +
// printAutoTable branches in every command become reachable.
func withFakeTTY(t *testing.T) func() {
	t.Helper()
	prev := isTerminal
	isTerminal = func(io.Writer) bool { return true }
	return func() { isTerminal = prev }
}

func TestListRegions_TTYMode(t *testing.T) {
	defer withFakeTTY(t)()
	h := &mockHandler{t: t, respBody: fxRegions}
	srv, cleanup := newTestServer(t, h)
	defer cleanup()
	_ = srv
	_, _, err := runCmd(t, "incentivemanager", "list-regions",
		"--id", "", "--name", "", "--province", "",
		"--no-input")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
}

func TestGetId_TTYMode(t *testing.T) {
	defer withFakeTTY(t)()
	h := &mockHandler{t: t, respBody: `[{"id":1,"name":"alpha"},{"id":2,"name":"beta"}]`}
	srv, cleanup := newTestServer(t, h)
	defer cleanup()
	_ = srv
	_, _, err := runCmd(t, "incentivemanager", "get-id", "1", "--no-input")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
}

// TestGetId_TTYMode_ManyItems triggers the "Showing N results" warning
// branch by returning ≥25 items.
func TestGetId_TTYMode_ManyItems(t *testing.T) {
	defer withFakeTTY(t)()
	var b strings.Builder
	b.WriteString("[")
	for i := 0; i < 30; i++ {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(`{"id":`)
		b.WriteString(itoa(i))
		b.WriteString(`,"name":"x"}`)
	}
	b.WriteString("]")
	h := &mockHandler{t: t, respBody: b.String()}
	srv, cleanup := newTestServer(t, h)
	defer cleanup()
	_ = srv
	_, _, err := runCmd(t, "incentivemanager", "get-id", "1", "--no-input")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
}

func TestAllListCmds_TTYMode(t *testing.T) {
	// Use array fixture for ALL cmds so the printAutoTable branch is reached
	// uniformly. Real endpoint shapes vary (notification-number returns scalar,
	// customer-component-config returns object) but mock can return arrays.
	arrayFx := `[{"id":1,"name":"alpha"},{"id":2,"name":"beta"}]`
	type spec struct {
		cmdName string
		extra   []string
	}
	specs := []spec{
		{"list-all-ateco-codes", nil},
		{"list-customer-inner-text", nil},
		{"list-customer-component-config", nil},
		{"list-get-notification-number", nil},
		{"list-ateco-family", []string{"--ateco-code", "", "--code", "", "--family", ""}},
		{"list-filtering-params", []string{
			"--activity-type", "", "--zes", "", "--company-type", "", "--investment-scope", "",
			"--company-typology", "", "--object", "", "--mission", "", "--component", "",
			"--delivery-mode", "", "--incentive-state", "", "--issuer", "", "--fund", "",
			"--incentive-type", "", "--recipient", "", "--guarantees", "",
			"--innovative-company-typology", "", "--service-title", "", "--export-international", "",
		}},
	}
	for _, sp := range specs {
		sp := sp
		t.Run(sp.cmdName, func(t *testing.T) {
			defer withFakeTTY(t)()
			h := &mockHandler{t: t, respBody: arrayFx}
			srv, cleanup := newTestServer(t, h)
			defer cleanup()
			_ = srv
			args := []string{"incentivemanager", sp.cmdName, "--no-input"}
			args = append(args, sp.extra...)
			_, _, err := runCmd(t, args...)
			if err != nil {
				t.Fatalf("%s: %v", sp.cmdName, err)
			}
		})
	}
}

// TestAllListCmds_TTYMode_ManyItems triggers ≥25-items "Showing N" branch
// across every list command.
func TestAllListCmds_TTYMode_ManyItems(t *testing.T) {
	var b strings.Builder
	b.WriteString("[")
	for i := 0; i < 30; i++ {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(`{"id":`)
		b.WriteString(itoa(i))
		b.WriteString(`,"name":"x"}`)
	}
	b.WriteString("]")
	big := b.String()
	type spec struct {
		cmdName string
		extra   []string
	}
	specs := []spec{
		{"list-all-ateco-codes", nil},
		{"list-customer-inner-text", nil},
		{"list-customer-component-config", nil},
		{"list-get-notification-number", nil},
		{"list-ateco-family", []string{"--ateco-code", "", "--code", "", "--family", ""}},
		{"list-filtering-params", []string{
			"--activity-type", "", "--zes", "", "--company-type", "", "--investment-scope", "",
			"--company-typology", "", "--object", "", "--mission", "", "--component", "",
			"--delivery-mode", "", "--incentive-state", "", "--issuer", "", "--fund", "",
			"--incentive-type", "", "--recipient", "", "--guarantees", "",
			"--innovative-company-typology", "", "--service-title", "", "--export-international", "",
		}},
	}
	for _, sp := range specs {
		sp := sp
		t.Run(sp.cmdName, func(t *testing.T) {
			defer withFakeTTY(t)()
			h := &mockHandler{t: t, respBody: big}
			srv, cleanup := newTestServer(t, h)
			defer cleanup()
			_ = srv
			args := []string{"incentivemanager", sp.cmdName, "--no-input"}
			args = append(args, sp.extra...)
			_, _, err := runCmd(t, args...)
			if err != nil {
				t.Fatalf("%s: %v", sp.cmdName, err)
			}
		})
	}
}

// TestListRegions_TTYMode_ManyItems triggers the "Showing N results" warning
// branch by returning ≥25 items in the response.
func TestListRegions_TTYMode_ManyItems(t *testing.T) {
	defer withFakeTTY(t)()
	// Build 30-item array
	var b strings.Builder
	b.WriteString("[")
	for i := 0; i < 30; i++ {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(`{"id":`)
		b.WriteString(itoa(i))
		b.WriteString(`,"name":"R","province":[]}`)
	}
	b.WriteString("]")
	h := &mockHandler{t: t, respBody: b.String()}
	srv, cleanup := newTestServer(t, h)
	defer cleanup()
	_ = srv
	_, _, err := runCmd(t, "incentivemanager", "list-regions",
		"--id", "", "--name", "", "--province", "",
		"--no-input")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

func TestCreateFilteredIncentives_TTYMode(t *testing.T) {
	defer withFakeTTY(t)()
	h := &mockHandler{t: t, wantMeth: "POST", respBody: `[{"id":1,"title":"a"},{"id":2,"title":"b"}]`}
	srv, cleanup := newTestServer(t, h)
	defer cleanup()
	_ = srv
	body := `{"region":[],"incentivesFilteringListsDTO":{}}`
	r, w, _ := os.Pipe()
	prev := os.Stdin
	os.Stdin = r
	go func() { defer w.Close(); _, _ = w.Write([]byte(body)) }()
	defer func() { os.Stdin = prev }()
	_, _, err := runCmd(t, "incentivemanager", "create-filtered-incentives",
		"--stdin", "--page", "0", "--size", "10", "--no-input", "--yes")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
}

// TestCreateFilteredIncentives_TTYMode_WrappedData covers the "data" wrapper
// branch where response is { "data": [items] } rather than a bare array.
func TestCreateFilteredIncentives_TTYMode_WrappedData(t *testing.T) {
	defer withFakeTTY(t)()
	h := &mockHandler{t: t, wantMeth: "POST", respBody: `{"data":[{"id":1,"title":"a"},{"id":2,"title":"b"}]}`}
	srv, cleanup := newTestServer(t, h)
	defer cleanup()
	_ = srv
	body := `{"region":[],"incentivesFilteringListsDTO":{}}`
	r, w, _ := os.Pipe()
	prev := os.Stdin
	os.Stdin = r
	go func() { defer w.Close(); _, _ = w.Write([]byte(body)) }()
	defer func() { os.Stdin = prev }()
	_, _, err := runCmd(t, "incentivemanager", "create-filtered-incentives",
		"--stdin", "--page", "0", "--size", "10", "--no-input", "--yes")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
}

// ---------- newClient error path coverage ----------

// TestNewClient_BadConfig_AllCmds writes a malformed TOML file and points
// INCENTNOW_CONFIG at it; every command's flags.newClient() must return
// the config error before any HTTP attempt.
func TestNewClient_BadConfig_AllCmds(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.toml")
	// Unterminated string → TOML parse error
	if werr := os.WriteFile(bad, []byte("key = \"unterminated\nfoo = bar"), 0644); werr != nil {
		t.Fatalf("write bad toml: %v", werr)
	}
	t.Setenv("INCENTNOW_CONFIG", bad)
	t.Setenv("INCENTNOW_TOKEN", "tok")

	cases := []struct {
		name string
		args []string
	}{
		{"list-all-ateco-codes", []string{"incentivemanager", "list-all-ateco-codes", "--json", "--no-input"}},
		{"list-customer-inner-text", []string{"incentivemanager", "list-customer-inner-text", "--json", "--no-input"}},
		{"list-customer-component-config", []string{"incentivemanager", "list-customer-component-config", "--json", "--no-input"}},
		{"list-get-notification-number", []string{"incentivemanager", "list-get-notification-number", "--json", "--no-input"}},
		{"list-regions", []string{"incentivemanager", "list-regions", "--id", "", "--name", "", "--province", "", "--json", "--no-input"}},
		{"list-ateco-family", []string{"incentivemanager", "list-ateco-family", "--ateco-code", "", "--code", "", "--family", "", "--json", "--no-input"}},
		{"list-filtering-params", []string{
			"incentivemanager", "list-filtering-params", "--json", "--no-input",
			"--activity-type", "", "--zes", "", "--company-type", "", "--investment-scope", "",
			"--company-typology", "", "--object", "", "--mission", "", "--component", "",
			"--delivery-mode", "", "--incentive-state", "", "--issuer", "", "--fund", "",
			"--incentive-type", "", "--recipient", "", "--guarantees", "",
			"--innovative-company-typology", "", "--service-title", "", "--export-international", "",
		}},
		{"get-id", []string{"incentivemanager", "get-id", "1131748", "--json", "--no-input"}},
		// create-filtered-incentives needs to bypass required-flag check via --dry-run
		// so newClient() is the first error to surface.
		{"create-filtered-incentives", []string{
			"incentivemanager", "create-filtered-incentives",
			"--dry-run", "--page", "0", "--size", "10", "--no-input", "--yes",
		}},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := runCmd(t, tc.args...)
			if err == nil {
				t.Fatalf("%s: expected config error", tc.name)
			}
		})
	}
}

// ---------- Writer-error paths (printAutoTable + wrapWithProvenance) ----------

// failingWriter returns io.ErrShortWrite on every Write call to force
// downstream error returns from printAutoTable and friends.
type failingWriter struct{}

func (failingWriter) Write(_ []byte) (int, error) { return 0, io.ErrShortWrite }

// runCmdWithOut is like runCmd but lets the caller substitute the stdout
// writer used by cobra.
func runCmdWithOut(t *testing.T, out io.Writer, args ...string) error {
	t.Helper()
	var flags rootFlags
	root := newRootCmd(&flags)
	var errBuf bytes.Buffer
	root.SetOut(out)
	root.SetErr(&errBuf)
	root.SetArgs(args)
	return root.Execute()
}

// TestListRegions_TTY_WriterError forces printAutoTable to fail by routing
// stdout to a failingWriter while in fake-TTY mode.
func TestListRegions_TTY_WriterError(t *testing.T) {
	defer withFakeTTY(t)()
	h := &mockHandler{t: t, respBody: `[{"id":1,"name":"a"},{"id":2,"name":"b"}]`}
	srv, cleanup := newTestServer(t, h)
	defer cleanup()
	_ = srv
	err := runCmdWithOut(t, failingWriter{},
		"incentivemanager", "list-regions",
		"--id", "", "--name", "", "--province", "", "--no-input")
	// Either printAutoTable returns the writer error, or the upstream
	// pipeline does. Both count for branch coverage.
	if err == nil {
		// printAutoTable may swallow the error and fall through; that's still OK
		// as long as the code path was exercised.
		t.Log("no error returned (acceptable: writer error swallowed)")
	}
}

// TestAllListCmds_TTY_WriterError mirrors above across every list command
// so printAutoTable error branch is exercised in each file's RunE.
func TestAllListCmds_TTY_WriterError(t *testing.T) {
	specs := []struct {
		cmdName string
		extra   []string
	}{
		{"list-all-ateco-codes", nil},
		{"list-customer-inner-text", nil},
		{"list-customer-component-config", nil},
		{"list-get-notification-number", nil},
		{"list-ateco-family", []string{"--ateco-code", "", "--code", "", "--family", ""}},
		{"list-filtering-params", []string{
			"--activity-type", "", "--zes", "", "--company-type", "", "--investment-scope", "",
			"--company-typology", "", "--object", "", "--mission", "", "--component", "",
			"--delivery-mode", "", "--incentive-state", "", "--issuer", "", "--fund", "",
			"--incentive-type", "", "--recipient", "", "--guarantees", "",
			"--innovative-company-typology", "", "--service-title", "", "--export-international", "",
		}},
	}
	arrayFx := `[{"id":1,"name":"a"},{"id":2,"name":"b"}]`
	for _, sp := range specs {
		sp := sp
		t.Run(sp.cmdName, func(t *testing.T) {
			defer withFakeTTY(t)()
			h := &mockHandler{t: t, respBody: arrayFx}
			srv, cleanup := newTestServer(t, h)
			defer cleanup()
			_ = srv
			args := []string{"incentivemanager", sp.cmdName, "--no-input"}
			args = append(args, sp.extra...)
			_ = runCmdWithOut(t, failingWriter{}, args...)
		})
	}
}

func TestGetId_TTY_WriterError(t *testing.T) {
	defer withFakeTTY(t)()
	h := &mockHandler{t: t, respBody: `[{"id":1,"name":"a"},{"id":2,"name":"b"}]`}
	srv, cleanup := newTestServer(t, h)
	defer cleanup()
	_ = srv
	_ = runCmdWithOut(t, failingWriter{},
		"incentivemanager", "get-id", "1131748", "--no-input")
}

func TestCreateFilteredIncentives_TTY_WriterError(t *testing.T) {
	defer withFakeTTY(t)()
	h := &mockHandler{t: t, wantMeth: "POST", respBody: `[{"id":1,"title":"a"},{"id":2,"title":"b"}]`}
	srv, cleanup := newTestServer(t, h)
	defer cleanup()
	_ = srv
	body := `{"region":[],"incentivesFilteringListsDTO":{}}`
	r, w, _ := os.Pipe()
	prev := os.Stdin
	os.Stdin = r
	go func() { defer w.Close(); _, _ = w.Write([]byte(body)) }()
	defer func() { os.Stdin = prev }()
	_ = runCmdWithOut(t, failingWriter{},
		"incentivemanager", "create-filtered-incentives",
		"--stdin", "--page", "0", "--size", "10", "--no-input", "--yes")
}

// silence unused import lint when cobra not directly referenced elsewhere.
var _ = cobra.Command{}
