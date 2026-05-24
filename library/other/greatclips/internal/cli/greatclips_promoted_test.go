// Copyright 2026 yattalo. Licensed under Apache-2.0. See LICENSE.
// Deterministic tests for GreatClips promoted commands. The tests use
// httptest and dry-run only; they never call GreatClips or Styleware hosts.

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

func runGreatClipsCmd(t *testing.T, args ...string) (stdout string, stderr string, err error) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	if _, ok := os.LookupEnv("GREATCLIPS_CONFIG"); !ok {
		t.Setenv("GREATCLIPS_CONFIG", filepath.Join(t.TempDir(), "missing-config.toml"))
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

func withFakeGreatClipsTTY(t *testing.T) func() {
	t.Helper()
	prev := isTerminal
	isTerminal = func(io.Writer) bool { return true }
	return func() { isTerminal = prev }
}

type failingGreatClipsWriter struct{}

func (failingGreatClipsWriter) Write([]byte) (int, error) {
	return 0, io.ErrClosedPipe
}

func withGreatClipsStylewareBase(t *testing.T, baseURL string) {
	t.Helper()
	prev := stylewareAPIBaseURL
	stylewareAPIBaseURL = baseURL
	t.Cleanup(func() { stylewareAPIBaseURL = prev })
}

func greatClipsArrayFixture(label string, n int) string {
	var b strings.Builder
	b.WriteByte('[')
	for i := 0; i < n; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `{"id":"%s-%02d","name":"%s %02d","status":"open","waitMinutes":%d}`,
			label, i+1, label, i+1, 10+i)
	}
	b.WriteByte(']')
	return b.String()
}

func newGreatClipsMockServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(r.URL.RawQuery, "fail") {
			http.Error(w, `{"error":"boom"}`, http.StatusBadRequest)
			return
		}
		switch r.URL.Path {
		case "/customer/geo-names/postal-code":
			if r.Method != http.MethodPost {
				http.NotFound(w, r)
				return
			}
			_, _ = w.Write([]byte(greatClipsArrayFixture("geo", 26)))
		case "/customer/salon-hours/upcoming":
			_, _ = w.Write([]byte(greatClipsArrayFixture("hours", 26)))
		case "/cmp2/profile/get":
			_, _ = w.Write([]byte(`{"id":123,"name":"Test Customer","status":"active","description":"verbose"}`))
		case "/customer/status":
			_, _ = w.Write([]byte(`{"id":"status-01","name":"Active Check-In","status":"waiting","position":2}`))
		case "/store/waitTime":
			if r.Method != http.MethodPost {
				http.NotFound(w, r)
				return
			}
			_, _ = w.Write([]byte(greatClipsArrayFixture("wait", 26)))
		case "/customer/checkIn":
			if r.Method != http.MethodPost {
				http.NotFound(w, r)
				return
			}
			_, _ = w.Write([]byte(`{"id":"checkin-01","name":"Ada Lovelace","status":"checked_in","description":"verbose"}`))
		case "/customer/cancel":
			if r.Method != http.MethodPost {
				http.NotFound(w, r)
				return
			}
			_, _ = w.Write([]byte(`{"id":"cancel-01","name":"Cancel","status":"cancelled"}`))
		default:
			http.NotFound(w, r)
		}
	}))
}

func newGreatClipsStaticServer(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
}

func TestGreatClipsPromoted_ParentRegistersCommands(t *testing.T) {
	var flags rootFlags
	root := newRootCmd(&flags)
	for _, name := range []string{"cancel", "checkin", "customer", "geo", "hours", "status", "wait"} {
		if cmd, _, err := root.Find([]string{name}); err != nil || cmd == nil || cmd.Name() != name {
			t.Fatalf("root.Find(%q) = cmd=%v err=%v", name, cmd, err)
		}
	}
}

func TestGreatClipsPromoted_ValidationAndDryRun(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{"geo", []string{"geo"}, `required flag "query" not set`},
		{"hours", []string{"hours"}, `required flag "salon" not set`},
		{"wait", []string{"wait"}, `required flag "store-number" not set`},
		{"checkin-first", []string{"checkin"}, `required flag "first-name" not set`},
		{"checkin-last", []string{"checkin", "--first-name", "Ada"}, `required flag "last-name" not set`},
		{"checkin-phone", []string{"checkin", "--first-name", "Ada", "--last-name", "Lovelace"}, `required flag "phone-number" not set`},
		{"checkin-salon", []string{"checkin", "--first-name", "Ada", "--last-name", "Lovelace", "--phone-number", "(520) 907-6052"}, `required flag "salon-number" not set`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := runGreatClipsCmd(t, tc.args...); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("%v err = %v, want %s", tc.args, err, tc.want)
			}
		})
	}

	dryRuns := [][]string{
		{"geo", "--agent", "--dry-run", "--query", "98040", "--limit", "3"},
		{"hours", "--agent", "--dry-run", "--salon", "1234"},
		{"wait", "--agent", "--dry-run", "--store-number", "1234"},
		{"checkin", "--agent", "--dry-run", "--first-name", "Ada", "--last-name", "Lovelace", "--phone-number", "(520) 907-6052", "--salon-number", "1234", "--guests", "2"},
		{"cancel", "--agent", "--dry-run"},
		{"customer", "--agent", "--dry-run"},
		{"status", "--agent", "--dry-run"},
	}
	for _, args := range dryRuns {
		stdout, _, err := runGreatClipsCmd(t, args...)
		if err != nil {
			t.Fatalf("%v dry-run: %v", args, err)
		}
		if !strings.Contains(stdout, `"dry_run"`) {
			t.Fatalf("%v dry-run stdout = %s", args, stdout)
		}
	}

	t.Setenv("GREATCLIPS_PROFILE_ID", "not-an-int")
	if _, _, err := runGreatClipsCmd(t, "checkin", "--first-name", "Ada", "--last-name", "Lovelace", "--phone-number", "5209076052", "--salon-number", "1234"); err == nil || !strings.Contains(err.Error(), "not a valid integer") {
		t.Fatalf("checkin invalid profile err = %v", err)
	}
}

func TestGreatClipsPromoted_LiveMockOutputsAndErrors(t *testing.T) {
	srv := newGreatClipsMockServer(t)
	defer srv.Close()
	t.Setenv("GREATCLIPS_BASE_URL", srv.URL)
	withGreatClipsStylewareBase(t, srv.URL)

	arrayCases := []struct {
		name      string
		baseArgs  []string
		tableWant string
	}{
		{name: "geo", baseArgs: []string{"geo", "--query", "98040"}, tableWant: "geo 01"},
		{name: "hours", baseArgs: []string{"hours", "--salon", "1234"}, tableWant: "hours 01"},
		{name: "wait", baseArgs: []string{"wait", "--store-number", "1234"}, tableWant: "wait 01"},
	}
	for _, tc := range arrayCases {
		t.Run(tc.name, func(t *testing.T) {
			stdout, _, err := runGreatClipsCmd(t, append(tc.baseArgs, "--json", "--select", "id,name")...)
			if err != nil {
				t.Fatalf("%s json: %v", tc.name, err)
			}
			if !strings.Contains(stdout, "-01") {
				t.Fatalf("%s json stdout = %s", tc.name, stdout)
			}

			stdout, _, err = runGreatClipsCmd(t, append(tc.baseArgs, "--agent")...)
			if err != nil {
				t.Fatalf("%s compact: %v", tc.name, err)
			}
			if !strings.Contains(stdout, "-01") {
				t.Fatalf("%s compact stdout = %s", tc.name, stdout)
			}

			stdout, _, err = runGreatClipsCmd(t, append(tc.baseArgs, "--csv")...)
			if err != nil {
				t.Fatalf("%s csv: %v", tc.name, err)
			}
			if !strings.Contains(stdout, "id") {
				t.Fatalf("%s csv stdout = %s", tc.name, stdout)
			}

			restore := withFakeGreatClipsTTY(t)
			stdout, _, err = runGreatClipsCmd(t, tc.baseArgs...)
			restore()
			if err != nil {
				t.Fatalf("%s table: %v", tc.name, err)
			}
			if !strings.Contains(stdout, tc.tableWant) {
				t.Fatalf("%s table stdout = %s", tc.name, stdout)
			}
		})
	}

	objectCases := [][]string{
		{"customer", "--json", "--select", "id,name"},
		{"customer", "--agent"},
		{"status", "--json", "--select", "id,status"},
		{"status", "--agent"},
		{"checkin", "--json", "--select", "id,status", "--first-name", "Ada", "--last-name", "Lovelace", "--phone-number", "(520) 907-6052", "--salon-number", "1234"},
		{"checkin", "--agent", "--first-name", "Ada", "--last-name", "Lovelace", "--phone-number", "(520) 907-6052", "--salon-number", "1234"},
		{"cancel", "--json", "--select", "id,status"},
		{"cancel", "--agent"},
	}
	for _, args := range objectCases {
		stdout, _, err := runGreatClipsCmd(t, args...)
		if err != nil {
			t.Fatalf("%v object: %v", args, err)
		}
		if !strings.Contains(stdout, "id") && !strings.Contains(stdout, "status") {
			t.Fatalf("%v object stdout = %s", args, stdout)
		}
	}

	t.Setenv("GREATCLIPS_IP_ADDRESS", "127.0.0.1")
	t.Setenv("GREATCLIPS_PROFILE_ID", "42")
	stdout, _, err := runGreatClipsCmd(t, "checkin", "--json", "--first-name", "Ada", "--last-name", "Lovelace", "--phone-number", "(520) 907-6052", "--salon-number", "1234")
	if err != nil {
		t.Fatalf("checkin env body: %v", err)
	}
	if !strings.Contains(stdout, "checkin-01") {
		t.Fatalf("checkin env stdout = %s", stdout)
	}

	arraySrv := newGreatClipsStaticServer(t, http.StatusOK, greatClipsArrayFixture("object-table", 26))
	defer arraySrv.Close()
	t.Setenv("GREATCLIPS_BASE_URL", arraySrv.URL)
	withGreatClipsStylewareBase(t, arraySrv.URL)
	tableObjectCases := [][]string{
		{"customer"},
		{"status"},
		{"cancel"},
		{"checkin", "--first-name", "Ada", "--last-name", "Lovelace", "--phone-number", "5209076052", "--salon-number", "1234"},
	}
	for _, args := range tableObjectCases {
		restore := withFakeGreatClipsTTY(t)
		stdout, _, err = runGreatClipsCmd(t, args...)
		restore()
		if err != nil {
			t.Fatalf("%v table array: %v", args, err)
		}
		if !strings.Contains(stdout, "object-table 01") {
			t.Fatalf("%v table stdout = %s", args, stdout)
		}
	}

	for _, args := range [][]string{{"customer"}, {"status"}, {"cancel"}} {
		var flags rootFlags
		root := newRootCmd(&flags)
		root.SetOut(failingGreatClipsWriter{})
		root.SetErr(&bytes.Buffer{})
		root.SetArgs(args)
		restore := withFakeGreatClipsTTY(t)
		err = root.Execute()
		restore()
		if err == nil {
			t.Fatalf("%v writer error: got nil", args)
		}
	}
}

func TestGreatClipsPromoted_APIAndConfigErrors(t *testing.T) {
	errorSrv := newGreatClipsStaticServer(t, http.StatusBadRequest, `{"error":"boom"}`)
	defer errorSrv.Close()
	t.Setenv("GREATCLIPS_BASE_URL", errorSrv.URL)
	withGreatClipsStylewareBase(t, errorSrv.URL)

	cases := [][]string{
		{"geo", "--query", "98040"},
		{"hours", "--salon", "1234"},
		{"wait", "--store-number", "1234"},
		{"customer"},
		{"status"},
		{"checkin", "--first-name", "Ada", "--last-name", "Lovelace", "--phone-number", "5209076052", "--salon-number", "1234"},
		{"cancel"},
	}
	for _, args := range cases {
		if _, _, err := runGreatClipsCmd(t, args...); err == nil {
			t.Fatalf("%v API error: got nil", args)
		}
	}

	badConfig := filepath.Join(t.TempDir(), "bad.toml")
	if err := os.WriteFile(badConfig, []byte("base_url = [\n"), 0o600); err != nil {
		t.Fatalf("write bad config: %v", err)
	}
	for _, args := range [][]string{
		{"geo", "--config", badConfig, "--dry-run", "--query", "98040"},
		{"hours", "--config", badConfig, "--dry-run", "--salon", "1234"},
		{"customer", "--config", badConfig, "--dry-run"},
		{"status", "--config", badConfig, "--dry-run"},
		{"wait", "--config", badConfig, "--dry-run", "--store-number", "1234"},
		{"checkin", "--config", badConfig, "--dry-run", "--first-name", "Ada", "--last-name", "Lovelace", "--phone-number", "5209076052", "--salon-number", "1234"},
		{"cancel", "--config", badConfig, "--dry-run"},
	} {
		if _, _, err := runGreatClipsCmd(t, args...); err == nil || !strings.Contains(err.Error(), "parsing config") {
			t.Fatalf("%v bad config err = %v", args, err)
		}
	}
}
