// Copyright 2026 yattalo. Licensed under Apache-2.0. See LICENSE.
// Manual tests for high-value promoted Open-Meteo commands. They keep the
// gate deterministic by exercising the generated request path through --dry-run
// instead of calling the public API.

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

func runOpenMeteoCmd(t *testing.T, args ...string) (stdout string, stderr string, err error) {
	t.Helper()
	if _, ok := os.LookupEnv("OPEN_METEO_CONFIG"); !ok {
		t.Setenv("OPEN_METEO_CONFIG", filepath.Join(t.TempDir(), "missing-config.toml"))
	}
	if _, ok := os.LookupEnv("OPEN_METEO_BASE_URL"); !ok {
		t.Setenv("OPEN_METEO_BASE_URL", "https://api.open-meteo.test")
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

func withFakeOpenMeteoTTY(t *testing.T) func() {
	t.Helper()
	prev := isTerminal
	isTerminal = func(io.Writer) bool { return true }
	return func() { isTerminal = prev }
}

func openMeteoArrayFixture(n int) string {
	var b strings.Builder
	b.WriteByte('[')
	for i := 0; i < n; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `{"id":%d,"name":"station-%02d","status":"ok","amount":%.1f}`, i+1, i+1, float64(i)+0.5)
	}
	b.WriteByte(']')
	return b.String()
}

func newOpenMeteoMockServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("latitude") == "500" || r.URL.Query().Get("name") == "fail" {
			http.Error(w, `{"error":"boom"}`, http.StatusBadRequest)
			return
		}
		if r.URL.Query().Get("latitude") == "malformed" || r.URL.Query().Get("name") == "malformed" {
			_, _ = w.Write([]byte(`{`))
			return
		}
		switch r.URL.Path {
		case "/v1/forecast", "/v1/elevation", "/v1/search":
			_, _ = w.Write([]byte(openMeteoArrayFixture(26)))
		default:
			http.NotFound(w, r)
		}
	}))
}

func TestOpenMeteoPromoted_ParentRegistersCommands(t *testing.T) {
	var flags rootFlags
	root := newRootCmd(&flags)
	for _, name := range []string{"forecast", "elevation", "geocode"} {
		if cmd, _, err := root.Find([]string{name}); err != nil || cmd == nil || cmd.Name() != name {
			t.Fatalf("root.Find(%q) = cmd=%v err=%v", name, cmd, err)
		}
	}
	geocode, _, err := root.Find([]string{"geocode", "search"})
	if err != nil || geocode == nil || geocode.Name() != "search" {
		t.Fatalf("root.Find(geocode search) = cmd=%v err=%v", geocode, err)
	}
}

func TestForecastPromoted_DryRunBuildsFullRequest(t *testing.T) {
	stdout, _, err := runOpenMeteoCmd(
		t,
		"forecast",
		"--agent",
		"--dry-run",
		"--latitude", "45.4642",
		"--longitude", "9.1900",
		"--elevation", "120",
		"--hourly", "temperature_2m",
		"--daily", "temperature_2m_max",
		"--current", "temperature_2m",
		"--minutely-15", "precipitation",
		"--temperature-unit", "fahrenheit",
		"--wind-speed-unit", "mph",
		"--precipitation-unit", "inch",
		"--timeformat", "unixtime",
		"--timezone", "Europe/Rome",
		"--past-days", "1",
		"--forecast-days", "3",
		"--forecast-hours", "12",
		"--forecast-minutely-15", "8",
		"--past-hours", "2",
		"--past-minutely-15", "4",
		"--start-date", "2026-05-20",
		"--end-date", "2026-05-21",
		"--start-hour", "2026-05-20T00:00",
		"--end-hour", "2026-05-21T00:00",
		"--models", "best_match",
		"--cell-selection", "nearest",
	)
	if err != nil {
		t.Fatalf("forecast dry-run: %v", err)
	}
	for _, want := range []string{`"dry_run": true`, `"source": "live"`} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("forecast stdout missing %s: %s", want, stdout)
		}
	}
}

func TestForecastPromoted_LiveServerOutputAndErrors(t *testing.T) {
	srv := newOpenMeteoMockServer(t)
	defer srv.Close()
	t.Setenv("OPEN_METEO_BASE_URL", srv.URL)
	restore := withFakeOpenMeteoTTY(t)
	stdout, _, err := runOpenMeteoCmd(t, "forecast", "--data-source", "live", "--no-cache", "--latitude", "45", "--longitude", "9")
	restore()
	if err != nil {
		t.Fatalf("forecast live table: %v", err)
	}
	if !strings.Contains(stdout, "station-") {
		t.Fatalf("forecast live stdout = %s", stdout)
	}
	stdout, _, err = runOpenMeteoCmd(t, "forecast", "--agent", "--dry-run", "--select", "dry_run", "--latitude", "45", "--longitude", "9")
	if err != nil {
		t.Fatalf("forecast select dry-run: %v", err)
	}
	if !strings.Contains(stdout, `"dry_run": true`) {
		t.Fatalf("forecast select stdout = %s", stdout)
	}
	if _, _, err = runOpenMeteoCmd(t, "forecast", "--data-source", "live", "--no-cache", "--latitude", "500", "--longitude", "9"); err == nil {
		t.Fatalf("forecast live API error: got nil")
	}
}

func TestForecastPromoted_ValidationBranches(t *testing.T) {
	if _, _, err := runOpenMeteoCmd(t, "forecast", "--longitude", "9"); err == nil || !strings.Contains(err.Error(), `required flag "latitude" not set`) {
		t.Fatalf("missing latitude err = %v", err)
	}
	if _, _, err := runOpenMeteoCmd(t, "forecast", "--latitude", "45"); err == nil || !strings.Contains(err.Error(), `required flag "longitude" not set`) {
		t.Fatalf("missing longitude err = %v", err)
	}
	stdout, _, err := runOpenMeteoCmd(
		t,
		"forecast",
		"--agent",
		"--dry-run",
		"--latitude", "45",
		"--longitude", "9",
		"--temperature-unit", "kelvin",
		"--wind-speed-unit", "warp",
		"--precipitation-unit", "bucket",
		"--timeformat", "epochish",
		"--cell-selection", "cloud",
	)
	if err != nil {
		t.Fatalf("forecast invalid allowed-set warning dry-run should not fail: %v", err)
	}
	if !strings.Contains(stdout, `"dry_run": true`) {
		t.Fatalf("forecast warning dry-run stdout = %s", stdout)
	}
}

func TestElevationPromoted_DryRunAndRequiredFlags(t *testing.T) {
	if _, _, err := runOpenMeteoCmd(t, "elevation", "--longitude", "9"); err == nil || !strings.Contains(err.Error(), `required flag "latitude" not set`) {
		t.Fatalf("missing latitude err = %v", err)
	}
	if _, _, err := runOpenMeteoCmd(t, "elevation", "--latitude", "45"); err == nil || !strings.Contains(err.Error(), `required flag "longitude" not set`) {
		t.Fatalf("missing longitude err = %v", err)
	}
	stdout, _, err := runOpenMeteoCmd(t, "elevation", "--agent", "--dry-run", "--latitude", "45.4642", "--longitude", "9.1900")
	if err != nil {
		t.Fatalf("elevation dry-run: %v", err)
	}
	if !strings.Contains(stdout, `"dry_run": true`) {
		t.Fatalf("elevation stdout = %s", stdout)
	}
	stdout, _, err = runOpenMeteoCmd(t, "elevation", "--agent", "--dry-run", "--select", "dry_run", "--latitude", "45.4642", "--longitude", "9.1900")
	if err != nil {
		t.Fatalf("elevation select dry-run: %v", err)
	}
	if !strings.Contains(stdout, `"dry_run": true`) {
		t.Fatalf("elevation select stdout = %s", stdout)
	}
	stdout, _, err = runOpenMeteoCmd(t, "elevation", "--csv", "--dry-run", "--latitude", "45.4642", "--longitude", "9.1900")
	if err != nil {
		t.Fatalf("elevation csv dry-run: %v", err)
	}
	if !strings.Contains(stdout, "dry_run") {
		t.Fatalf("elevation csv stdout = %s", stdout)
	}
	restore := withFakeOpenMeteoTTY(t)
	stdout, _, err = runOpenMeteoCmd(t, "elevation", "--dry-run", "--latitude", "45.4642", "--longitude", "9.1900")
	restore()
	if err != nil {
		t.Fatalf("elevation tty dry-run: %v", err)
	}
	if !strings.Contains(stdout, "dry_run") {
		t.Fatalf("elevation tty stdout = %s", stdout)
	}
}

func TestElevationPromoted_LiveServerOutputAndErrors(t *testing.T) {
	srv := newOpenMeteoMockServer(t)
	defer srv.Close()
	t.Setenv("OPEN_METEO_BASE_URL", srv.URL)
	restore := withFakeOpenMeteoTTY(t)
	stdout, _, err := runOpenMeteoCmd(t, "elevation", "--data-source", "live", "--no-cache", "--latitude", "45", "--longitude", "9")
	restore()
	if err != nil {
		t.Fatalf("elevation live table: %v", err)
	}
	if !strings.Contains(stdout, "station-") {
		t.Fatalf("elevation live stdout = %s", stdout)
	}
	if _, _, err = runOpenMeteoCmd(t, "elevation", "--data-source", "live", "--no-cache", "--latitude", "500", "--longitude", "9"); err == nil {
		t.Fatalf("elevation live API error: got nil")
	}
	if _, _, err = runOpenMeteoCmd(t, "elevation", "--json", "--data-source", "live", "--no-cache", "--latitude", "malformed", "--longitude", "9"); err != nil {
		t.Fatalf("elevation malformed JSON is wrapped as string, got err: %v", err)
	}
}

func TestGeocodeSearch_DryRunAndValidationBranches(t *testing.T) {
	if _, _, err := runOpenMeteoCmd(t, "geocode", "search"); err == nil || !strings.Contains(err.Error(), `required flag "name" not set`) {
		t.Fatalf("missing name err = %v", err)
	}
	stdout, _, err := runOpenMeteoCmd(t, "geocode", "search", "--agent", "--dry-run", "--name", "Milano", "--count", "2", "--language", "it", "--format", "json")
	if err != nil {
		t.Fatalf("geocode search dry-run: %v", err)
	}
	if !strings.Contains(stdout, `"dry_run": true`) {
		t.Fatalf("geocode search stdout = %s", stdout)
	}
	stdout, _, err = runOpenMeteoCmd(t, "geocode", "search", "--agent", "--dry-run", "--select", "dry_run", "--name", "Milano", "--count", "2", "--language", "it", "--format", "json")
	if err != nil {
		t.Fatalf("geocode select dry-run: %v", err)
	}
	if !strings.Contains(stdout, `"dry_run": true`) {
		t.Fatalf("geocode select stdout = %s", stdout)
	}
	stdout, _, err = runOpenMeteoCmd(t, "geocode", "search", "--agent", "--dry-run", "--name", "Milano", "--format", "yaml")
	if err != nil {
		t.Fatalf("geocode invalid format warning dry-run should not fail: %v", err)
	}
	if !strings.Contains(stdout, `"dry_run": true`) {
		t.Fatalf("geocode invalid-format stdout = %s", stdout)
	}
	stdout, _, err = runOpenMeteoCmd(t, "geocode", "search", "--csv", "--dry-run", "--name", "Milano")
	if err != nil {
		t.Fatalf("geocode csv dry-run: %v", err)
	}
	if !strings.Contains(stdout, "dry_run") {
		t.Fatalf("geocode csv stdout = %s", stdout)
	}
	restore := withFakeOpenMeteoTTY(t)
	stdout, _, err = runOpenMeteoCmd(t, "geocode", "search", "--dry-run", "--name", "Milano")
	restore()
	if err != nil {
		t.Fatalf("geocode tty dry-run: %v", err)
	}
	if !strings.Contains(stdout, "dry_run") {
		t.Fatalf("geocode tty stdout = %s", stdout)
	}
}

func TestGeocodeSearch_LiveServerOutputAndErrors(t *testing.T) {
	srv := newOpenMeteoMockServer(t)
	defer srv.Close()
	t.Setenv("OPEN_METEO_BASE_URL", srv.URL)
	restore := withFakeOpenMeteoTTY(t)
	stdout, _, err := runOpenMeteoCmd(t, "geocode", "search", "--data-source", "live", "--no-cache", "--name", "Milano")
	restore()
	if err != nil {
		t.Fatalf("geocode live table: %v", err)
	}
	if !strings.Contains(stdout, "station-") {
		t.Fatalf("geocode live stdout = %s", stdout)
	}
	if _, _, err = runOpenMeteoCmd(t, "geocode", "search", "--data-source", "live", "--no-cache", "--name", "fail"); err == nil {
		t.Fatalf("geocode live API error: got nil")
	}
	if _, _, err = runOpenMeteoCmd(t, "geocode", "search", "--json", "--data-source", "live", "--no-cache", "--name", "malformed"); err != nil {
		t.Fatalf("geocode malformed JSON is wrapped as string, got err: %v", err)
	}
}

func TestOpenMeteoPromoted_ConfigParseErrors(t *testing.T) {
	badConfig := filepath.Join(t.TempDir(), "bad.toml")
	if err := os.WriteFile(badConfig, []byte("base_url = [\n"), 0o600); err != nil {
		t.Fatalf("write bad config: %v", err)
	}
	cases := [][]string{
		{"forecast", "--config", badConfig, "--dry-run", "--latitude", "45", "--longitude", "9"},
		{"elevation", "--config", badConfig, "--dry-run", "--latitude", "45", "--longitude", "9"},
		{"geocode", "search", "--config", badConfig, "--dry-run", "--name", "Milano"},
	}
	for _, args := range cases {
		if _, _, err := runOpenMeteoCmd(t, args...); err == nil || !strings.Contains(err.Error(), "parsing config") {
			t.Fatalf("%v err = %v, want parsing config", args, err)
		}
	}
}

func TestOpenMeteoPromoted_AgentDryRunDoesNotTouchUserConfig(t *testing.T) {
	tmp := t.TempDir()
	configPath := filepath.Join(tmp, "open-meteo-config.toml")
	t.Setenv("OPEN_METEO_CONFIG", configPath)
	_, _, err := runOpenMeteoCmd(t, "elevation", "--agent", "--dry-run", "--latitude", "45", "--longitude", "9")
	if err != nil {
		t.Fatalf("elevation dry-run: %v", err)
	}
	if _, err := os.Stat(configPath); !os.IsNotExist(err) {
		t.Fatalf("dry-run should not create config file, stat err=%v", err)
	}
}
