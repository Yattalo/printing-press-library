// Copyright 2026 yattalo. Licensed under Apache-2.0. See LICENSE.
// Manual tests for Weather Goat promoted commands. They use direct command
// factories so global flags can be set without invoking public Open-Meteo APIs.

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

type weatherRunOptions struct {
	asJSON       bool
	compact      bool
	csv          bool
	plain        bool
	dryRun       bool
	noCache      bool
	selectFields string
	configPath   string
	dataSource   string
	tty          bool
}

func runWeatherCmd(t *testing.T, name string, opts weatherRunOptions, args ...string) (stdout string, stderr string, err error) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	if _, ok := os.LookupEnv("WEATHER_CONFIG"); !ok {
		t.Setenv("WEATHER_CONFIG", filepath.Join(t.TempDir(), "missing-config.toml"))
	}
	noColor = false
	humanFriendly = false
	if opts.dataSource == "" {
		opts.dataSource = "live"
	}
	var flags rootFlags
	flags.asJSON = opts.asJSON
	flags.compact = opts.compact
	flags.csv = opts.csv
	flags.plain = opts.plain
	flags.dryRun = opts.dryRun
	flags.noCache = opts.noCache
	flags.selectFields = opts.selectFields
	flags.configPath = opts.configPath
	flags.dataSource = opts.dataSource

	cmd := newWeatherPromotedTestCmd(t, name, &flags)
	var outBuf, errBuf bytes.Buffer
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)
	cmd.SetArgs(args)
	restore := func() {}
	if opts.tty {
		restore = withFakeWeatherTTY(t)
	}
	err = cmd.Execute()
	restore()
	return outBuf.String(), errBuf.String(), err
}

func newWeatherPromotedTestCmd(t *testing.T, name string, flags *rootFlags) interface {
	SetOut(io.Writer)
	SetErr(io.Writer)
	SetArgs([]string)
	Execute() error
} {
	t.Helper()
	switch name {
	case "air-quality":
		return newAirQualityPromotedCmd(flags)
	case "forecast":
		return newForecastPromotedCmd(flags)
	case "geocoding":
		return newGeocodingPromotedCmd(flags)
	case "history":
		return newHistoryPromotedCmd(flags)
	default:
		t.Fatalf("unknown promoted command %q", name)
	}
	return nil
}

func withFakeWeatherTTY(t *testing.T) func() {
	t.Helper()
	prev := isTerminal
	isTerminal = func(io.Writer) bool { return true }
	return func() { isTerminal = prev }
}

type failingWeatherWriter struct{}

func (failingWeatherWriter) Write([]byte) (int, error) {
	return 0, io.ErrClosedPipe
}

func weatherArrayFixture(label string, n int) string {
	var b strings.Builder
	b.WriteByte('[')
	for i := 0; i < n; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `{"id":"%s-%02d","name":"%s %02d","status":"ok","temperature":%.1f}`,
			label, i+1, label, i+1, 20.0+float64(i))
	}
	b.WriteByte(']')
	return b.String()
}

func newWeatherMockServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("latitude") == "500" || r.URL.Query().Get("name") == "fail" {
			http.Error(w, `{"error":"boom"}`, http.StatusBadRequest)
			return
		}
		if r.URL.Query().Get("latitude") == "501" || r.URL.Query().Get("name") == "malformed" {
			_, _ = w.Write([]byte(`{`))
			return
		}
		if r.URL.Query().Get("latitude") == "502" || r.URL.Query().Get("name") == "object" {
			fmt.Fprintf(w, `{"id":"%s-object","name":"%s object","status":"ok"}`, strings.Trim(r.URL.Path, "/"), strings.Trim(r.URL.Path, "/"))
			return
		}
		switch r.URL.Path {
		case "/air-quality":
			_, _ = w.Write([]byte(weatherArrayFixture("air", 26)))
		case "/archive":
			_, _ = w.Write([]byte(weatherArrayFixture("history", 26)))
		case "/forecast":
			_, _ = w.Write([]byte(weatherArrayFixture("forecast", 26)))
		case "/search":
			_, _ = w.Write([]byte(weatherArrayFixture("geocoding", 26)))
		default:
			http.NotFound(w, r)
		}
	}))
}

func TestWeatherGoatPromoted_CommandFactories(t *testing.T) {
	for _, name := range []string{"air-quality", "forecast", "geocoding", "history"} {
		var flags rootFlags
		cmd := newWeatherPromotedTestCmd(t, name, &flags)
		if cmd == nil {
			t.Fatalf("%s command factory returned nil", name)
		}
	}
}

func TestForecastPromoted_DryRunValidationLiveAndErrors(t *testing.T) {
	if _, _, err := runWeatherCmd(t, "forecast", weatherRunOptions{}, "--longitude", "9"); err == nil || !strings.Contains(err.Error(), `required flag "latitude" not set`) {
		t.Fatalf("forecast missing latitude err = %v", err)
	}
	if _, _, err := runWeatherCmd(t, "forecast", weatherRunOptions{}, "--latitude", "45"); err == nil || !strings.Contains(err.Error(), `required flag "longitude" not set`) {
		t.Fatalf("forecast missing longitude err = %v", err)
	}

	stdout, _, err := runWeatherCmd(t, "forecast", weatherRunOptions{asJSON: true, compact: true, dryRun: true},
		"--latitude", "45", "--longitude", "9", "--current", "temperature_2m", "--daily", "temperature_2m_max", "--timezone", "Europe/Rome", "--temperature-unit", "celsius", "--wind-speed-unit", "kmh", "--forecast-days", "3")
	if err != nil {
		t.Fatalf("forecast dry-run: %v", err)
	}
	if !strings.Contains(stdout, `"dry_run"`) {
		t.Fatalf("forecast dry-run stdout = %s", stdout)
	}

	exerciseWeatherLiveBranches(t, "forecast", []string{"--latitude", "45", "--longitude", "9"}, []string{"--latitude", "500", "--longitude", "9"}, []string{"--latitude", "501", "--longitude", "9"}, []string{"--latitude", "502", "--longitude", "9"}, "forecast 01")
}

func TestAirQualityPromoted_DryRunValidationLiveAndErrors(t *testing.T) {
	if _, _, err := runWeatherCmd(t, "air-quality", weatherRunOptions{}, "--longitude", "9"); err == nil || !strings.Contains(err.Error(), `required flag "latitude" not set`) {
		t.Fatalf("air-quality missing latitude err = %v", err)
	}
	if _, _, err := runWeatherCmd(t, "air-quality", weatherRunOptions{}, "--latitude", "45"); err == nil || !strings.Contains(err.Error(), `required flag "longitude" not set`) {
		t.Fatalf("air-quality missing longitude err = %v", err)
	}

	stdout, _, err := runWeatherCmd(t, "air-quality", weatherRunOptions{asJSON: true, dryRun: true},
		"--latitude", "45", "--longitude", "9", "--current", "us_aqi,pm2_5", "--timezone", "Europe/Rome")
	if err != nil {
		t.Fatalf("air-quality dry-run: %v", err)
	}
	if !strings.Contains(stdout, `"dry_run"`) {
		t.Fatalf("air-quality dry-run stdout = %s", stdout)
	}

	exerciseWeatherLiveBranches(t, "air-quality", []string{"--latitude", "45", "--longitude", "9"}, []string{"--latitude", "500", "--longitude", "9"}, []string{"--latitude", "501", "--longitude", "9"}, []string{"--latitude", "502", "--longitude", "9"}, "air 01")
}

func TestHistoryPromoted_DryRunValidationLiveAndErrors(t *testing.T) {
	if _, _, err := runWeatherCmd(t, "history", weatherRunOptions{}, "--longitude", "9", "--start-date", "2026-05-20", "--end-date", "2026-05-21"); err == nil || !strings.Contains(err.Error(), `required flag "latitude" not set`) {
		t.Fatalf("history missing latitude err = %v", err)
	}
	if _, _, err := runWeatherCmd(t, "history", weatherRunOptions{}, "--latitude", "45", "--start-date", "2026-05-20", "--end-date", "2026-05-21"); err == nil || !strings.Contains(err.Error(), `required flag "longitude" not set`) {
		t.Fatalf("history missing longitude err = %v", err)
	}
	if _, _, err := runWeatherCmd(t, "history", weatherRunOptions{}, "--latitude", "45", "--longitude", "9", "--end-date", "2026-05-21"); err == nil || !strings.Contains(err.Error(), `required flag "start-date" not set`) {
		t.Fatalf("history missing start-date err = %v", err)
	}
	if _, _, err := runWeatherCmd(t, "history", weatherRunOptions{}, "--latitude", "45", "--longitude", "9", "--start-date", "2026-05-20"); err == nil || !strings.Contains(err.Error(), `required flag "end-date" not set`) {
		t.Fatalf("history missing end-date err = %v", err)
	}

	base := []string{"--latitude", "45", "--longitude", "9", "--start-date", "2026-05-20", "--end-date", "2026-05-21"}
	stdout, _, err := runWeatherCmd(t, "history", weatherRunOptions{asJSON: true, dryRun: true},
		append(base, "--daily", "temperature_2m_max", "--timezone", "Europe/Rome", "--temperature-unit", "celsius")...)
	if err != nil {
		t.Fatalf("history dry-run: %v", err)
	}
	if !strings.Contains(stdout, `"dry_run"`) {
		t.Fatalf("history dry-run stdout = %s", stdout)
	}

	exerciseWeatherLiveBranches(t, "history", base, []string{"--latitude", "500", "--longitude", "9", "--start-date", "2026-05-20", "--end-date", "2026-05-21"}, []string{"--latitude", "501", "--longitude", "9", "--start-date", "2026-05-20", "--end-date", "2026-05-21"}, []string{"--latitude", "502", "--longitude", "9", "--start-date", "2026-05-20", "--end-date", "2026-05-21"}, "history 01")
}

func TestGeocodingPromoted_DryRunValidationLiveAndErrors(t *testing.T) {
	if _, _, err := runWeatherCmd(t, "geocoding", weatherRunOptions{}); err == nil || !strings.Contains(err.Error(), "name is required") {
		t.Fatalf("geocoding missing name err = %v", err)
	}

	stdout, _, err := runWeatherCmd(t, "geocoding", weatherRunOptions{asJSON: true, dryRun: true}, "Milano", "--count", "2", "--language", "it")
	if err != nil {
		t.Fatalf("geocoding dry-run: %v", err)
	}
	if !strings.Contains(stdout, `"dry_run"`) || !strings.Contains(stdout, "Milano") {
		t.Fatalf("geocoding dry-run stdout = %s", stdout)
	}

	srv := newWeatherMockServer(t)
	defer srv.Close()
	prevBase := geocodingBaseURL
	geocodingBaseURL = srv.URL
	defer func() { geocodingBaseURL = prevBase }()

	stdout, _, err = runWeatherCmd(t, "geocoding", weatherRunOptions{asJSON: true, selectFields: "id,name"}, "Milano")
	if err != nil {
		t.Fatalf("geocoding json live: %v", err)
	}
	if !strings.Contains(stdout, "geocoding-01") || !strings.Contains(stdout, `"meta"`) {
		t.Fatalf("geocoding json stdout = %s", stdout)
	}

	stdout, _, err = runWeatherCmd(t, "geocoding", weatherRunOptions{asJSON: true, compact: true}, "Milano")
	if err != nil {
		t.Fatalf("geocoding compact live: %v", err)
	}
	if !strings.Contains(stdout, `"meta"`) {
		t.Fatalf("geocoding compact stdout = %s", stdout)
	}

	stdout, _, err = runWeatherCmd(t, "geocoding", weatherRunOptions{csv: true}, "Milano")
	if err != nil {
		t.Fatalf("geocoding csv live: %v", err)
	}
	if !strings.Contains(stdout, "id") {
		t.Fatalf("geocoding csv stdout = %s", stdout)
	}

	stdout, _, err = runWeatherCmd(t, "geocoding", weatherRunOptions{tty: true}, "Milano")
	if err != nil {
		t.Fatalf("geocoding table live: %v", err)
	}
	if !strings.Contains(stdout, "geocoding 01") {
		t.Fatalf("geocoding table stdout = %s", stdout)
	}

	restore := withFakeWeatherTTY(t)
	var flags rootFlags
	flags.dataSource = "live"
	cmd := newGeocodingPromotedCmd(&flags)
	cmd.SetOut(failingWeatherWriter{})
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"Milano"})
	if err = cmd.Execute(); err == nil {
		t.Fatalf("geocoding table writer error: got nil")
	}
	restore()

	stdout, _, err = runWeatherCmd(t, "geocoding", weatherRunOptions{plain: true, tty: true}, "object")
	if err != nil {
		t.Fatalf("geocoding plain object live: %v", err)
	}
	if !strings.Contains(stdout, "search-object") {
		t.Fatalf("geocoding plain stdout = %s", stdout)
	}

	if _, _, err = runWeatherCmd(t, "geocoding", weatherRunOptions{}, "fail"); err == nil {
		t.Fatalf("geocoding API error: got nil")
	}
	if _, _, err = runWeatherCmd(t, "geocoding", weatherRunOptions{asJSON: true}, "malformed"); err == nil {
		t.Fatalf("geocoding malformed JSON error: got nil")
	}
}

func exerciseWeatherLiveBranches(t *testing.T, name string, okArgs, errorArgs, malformedArgs, objectArgs []string, tableNeedle string) {
	t.Helper()
	srv := newWeatherMockServer(t)
	defer srv.Close()
	t.Setenv("WEATHER_BASE_URL", srv.URL)

	stdout, _, err := runWeatherCmd(t, name, weatherRunOptions{asJSON: true, selectFields: "id,name"}, okArgs...)
	if err != nil {
		t.Fatalf("%s json live: %v", name, err)
	}
	if !strings.Contains(stdout, `"meta"`) {
		t.Fatalf("%s json stdout = %s", name, stdout)
	}

	stdout, _, err = runWeatherCmd(t, name, weatherRunOptions{asJSON: true, compact: true}, okArgs...)
	if err != nil {
		t.Fatalf("%s compact live: %v", name, err)
	}
	if !strings.Contains(stdout, `"meta"`) {
		t.Fatalf("%s compact stdout = %s", name, stdout)
	}

	stdout, _, err = runWeatherCmd(t, name, weatherRunOptions{csv: true}, okArgs...)
	if err != nil {
		t.Fatalf("%s csv live: %v", name, err)
	}
	if !strings.Contains(stdout, "id") {
		t.Fatalf("%s csv stdout = %s", name, stdout)
	}

	stdout, _, err = runWeatherCmd(t, name, weatherRunOptions{tty: true}, okArgs...)
	if err != nil {
		t.Fatalf("%s table live: %v", name, err)
	}
	if !strings.Contains(stdout, tableNeedle) {
		t.Fatalf("%s table stdout = %s", name, stdout)
	}

	stdout, _, err = runWeatherCmd(t, name, weatherRunOptions{plain: true, tty: true}, objectArgs...)
	if err != nil {
		t.Fatalf("%s plain object live: %v", name, err)
	}
	if !strings.Contains(stdout, "object") {
		t.Fatalf("%s plain stdout = %s", name, stdout)
	}

	if _, _, err = runWeatherCmd(t, name, weatherRunOptions{}, errorArgs...); err == nil {
		t.Fatalf("%s API error: got nil", name)
	}
	if _, _, err = runWeatherCmd(t, name, weatherRunOptions{asJSON: true}, malformedArgs...); err == nil {
		t.Fatalf("%s malformed JSON error: got nil", name)
	}
}

func TestWeatherGoatPromoted_ConfigParseErrors(t *testing.T) {
	badConfig := filepath.Join(t.TempDir(), "bad.toml")
	if err := os.WriteFile(badConfig, []byte("base_url = [\n"), 0o600); err != nil {
		t.Fatalf("write bad config: %v", err)
	}
	cases := []struct {
		name string
		args []string
	}{
		{name: "air-quality", args: []string{"--latitude", "45", "--longitude", "9"}},
		{name: "forecast", args: []string{"--latitude", "45", "--longitude", "9"}},
		{name: "history", args: []string{"--latitude", "45", "--longitude", "9", "--start-date", "2026-05-20", "--end-date", "2026-05-21"}},
	}
	for _, tc := range cases {
		if _, _, err := runWeatherCmd(t, tc.name, weatherRunOptions{dryRun: true, configPath: badConfig}, tc.args...); err == nil || !strings.Contains(err.Error(), "parsing config") {
			t.Fatalf("%s bad config err = %v", tc.name, err)
		}
	}
}
