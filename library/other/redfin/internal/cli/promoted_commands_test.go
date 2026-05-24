package cli

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mvanhorn/printing-press-library/library/other/redfin/internal/redfin"
	"github.com/mvanhorn/printing-press-library/library/other/redfin/internal/store"
	"github.com/spf13/cobra"
)

type failingRedfinWriter struct{}

func (failingRedfinWriter) Write([]byte) (int, error) {
	return 0, errors.New("writer failed")
}

func restoreRedfinEnv(key, value string, had bool) {
	if had {
		_ = os.Setenv(key, value)
		return
	}
	_ = os.Unsetenv(key)
}

func withRedfinPromotedServer(t *testing.T, h http.Handler) (*httptest.Server, func()) {
	t.Helper()
	srv := httptest.NewServer(h)
	home := t.TempDir()
	prevBase, hadBase := os.LookupEnv("REDFIN_BASE_URL")
	prevConfig, hadConfig := os.LookupEnv("REDFIN_CONFIG")
	prevHome, hadHome := os.LookupEnv("HOME")
	prevNoRefresh, hadNoRefresh := os.LookupEnv("REDFIN_NO_AUTO_REFRESH")
	if err := os.Setenv("REDFIN_BASE_URL", srv.URL); err != nil {
		t.Fatalf("set REDFIN_BASE_URL: %v", err)
	}
	if err := os.Setenv("REDFIN_CONFIG", filepath.Join(home, "missing-config.toml")); err != nil {
		t.Fatalf("set REDFIN_CONFIG: %v", err)
	}
	if err := os.Setenv("HOME", home); err != nil {
		t.Fatalf("set HOME: %v", err)
	}
	if err := os.Setenv("REDFIN_NO_AUTO_REFRESH", "1"); err != nil {
		t.Fatalf("set REDFIN_NO_AUTO_REFRESH: %v", err)
	}
	return srv, func() {
		srv.Close()
		restoreRedfinEnv("REDFIN_BASE_URL", prevBase, hadBase)
		restoreRedfinEnv("REDFIN_CONFIG", prevConfig, hadConfig)
		restoreRedfinEnv("HOME", prevHome, hadHome)
		restoreRedfinEnv("REDFIN_NO_AUTO_REFRESH", prevNoRefresh, hadNoRefresh)
	}
}

func runRedfinPromotedCmd(t *testing.T, args ...string) (string, string, error) {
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

func redfinEnvelope(payload string) string {
	return `{}&&{"version":1,"resultCode":0,"errorMessage":"Success","payload":` + payload + `}`
}

func redfinSearchPayload(count int) string {
	if count == 0 {
		return redfinEnvelope(`{"homes":[]}`)
	}
	return redfinEnvelope(`{"homes":[{"url":{"value":"/TX/Austin/123-Main/home/101"},"propertyId":101,"listingId":202,"mlsId":{"value":"MLS-1"},"mlsStatus":{"value":"Active"},"price":{"value":500000},"beds":{"value":3},"baths":{"value":2.5},"sqFt":{"value":1800},"yearBuilt":{"value":1999},"hoa":{"value":125},"dom":{"value":14},"timeOnRedfin":{"value":"2026-05-20"},"photos":{"items":[{"photoUrls":{"fullScreenPhotoUrl":"https://img.example/full.jpg"}}]},"streetLine":{"value":"123 Main St"},"city":{"value":"Austin"},"state":{"value":"TX"},"postalCode":{"value":"78704"},"latLong":{"value":{"latitude":30.25,"longitude":-97.75}}}]}`)
}

func redfinInitialPayload(url string) string {
	return redfinEnvelope(`{"propertyId":101,"listingId":202,"url":"` + url + `","streetAddress":{"streetLine":"123 Main St","city":"Austin","state":"TX","postalCode":"78704","latitude":30.25,"longitude":-97.75}}`)
}

func redfinAbovePayload() string {
	return redfinEnvelope(`{"mainHouseInfo":{"price":{"value":510000},"beds":{"value":4},"baths":{"value":3},"sqFt":{"value":2200},"propertyType":"Single Family","mlsDisplayName":"MLS-1","listingId":202,"propertyId":101,"mlsStatus":"Active","listingAddedDate":"2026-05-01","lastSaleData":{"lastSoldDate":"2022-01-01"},"hoaDues":{"value":75},"dom":{"value":9}},"mediaBrowserInfoBySourceId":{"photos":[{"photoUrls":{"fullScreenPhotoUrl":"https://img.example/detail.jpg"}}]}}`)
}

func redfinBelowPayload() string {
	return redfinEnvelope(`{"publicRecordsInfo":{"basicInfo":{"yearBuilt":2001,"lotSquareFootage":9000,"propertyType":"House"}},"propertyHistoryInfo":{"events":[{"eventDate":"2026-01-01","eventDescription":"Listed","price":{"value":510000},"source":"MLS"}]},"schoolsAndDistrictsInfo":{"servingThisHomeSchools":[{"name":"Zilker Elementary","gradeRange":"K-5","greatSchoolsRating":9}]},"avmInfo":{"predictedValue":{"value":520000}}}`)
}

func redfinTrendsPayload() string {
	return redfinEnvelope(`{"medianListPrice":"$500K","medianSalePrice":"$475K","medianSalePerSqFt":"$250","medianListPerSqFt":"$260","avgDaysOnMarket":"44","medianDom":"31","numHomesOnMarket":"120","avgNumOffers":"2.5","yoySalePerSqft":"-2.3%","yoyMedianSalePrice":"4.2%"}`)
}

func newPromotedMockMux(t *testing.T) *http.ServeMux {
	t.Helper()
	mux := http.NewServeMux()
	gisHits := 0
	mux.HandleFunc("/stingray/api/gis", func(w http.ResponseWriter, r *http.Request) {
		gisHits++
		if r.Method != http.MethodGet {
			t.Errorf("gis method = %s, want GET", r.Method)
		}
		if got := r.URL.Query().Get("region_id"); got != "30772" {
			t.Errorf("region_id = %q, want 30772", got)
		}
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("trigger") == "parse-error" {
			_, _ = io.WriteString(w, "{}&&not-json")
			return
		}
		if gisHits > 1 {
			_, _ = io.WriteString(w, redfinSearchPayload(0))
			return
		}
		_, _ = io.WriteString(w, redfinSearchPayload(1))
	})
	mux.HandleFunc("/stingray/api/home/details/initialInfo", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, redfinInitialPayload(""))
	})
	mux.HandleFunc("/stingray/api/home/details/aboveTheFold", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, redfinAbovePayload())
	})
	mux.HandleFunc("/stingray/api/home/details/belowTheFold", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, redfinBelowPayload())
	})
	mux.HandleFunc("/stingray/api/region/6/30772/12/aggregate-trends", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, redfinTrendsPayload())
	})
	mux.HandleFunc("/stingray/api/region/6/30772/24/aggregate-trends", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, redfinTrendsPayload())
	})
	return mux
}

func TestRedfinPromotedHomesHelpers(t *testing.T) {
	for _, tc := range []struct {
		in      string
		want    int
		wantErr bool
	}{
		{"for-sale", 1, false},
		{"active", 1, false},
		{"sold", 7, false},
		{"pending", 9, false},
		{"coming-soon", 130, false},
		{"", 1, false},
		{"bogus", 0, true},
	} {
		got, err := statusCodeFor(tc.in)
		if tc.wantErr {
			if err == nil {
				t.Fatalf("statusCodeFor(%q) expected error", tc.in)
			}
			continue
		}
		if err != nil || got != tc.want {
			t.Fatalf("statusCodeFor(%q) = %d, %v; want %d", tc.in, got, err, tc.want)
		}
	}

	for _, in := range []string{"house, condo,townhouse,multi,manufactured,land", "single-family", "multifamily", "house,,condo", ""} {
		if _, err := uiPropertyTypesFor(in); err != nil {
			t.Fatalf("uiPropertyTypesFor(%q): %v", in, err)
		}
	}
	if _, err := uiPropertyTypesFor("castle"); err == nil {
		t.Fatal("uiPropertyTypesFor(castle) expected error")
	}

	for in, want := range map[string]string{
		"1mo":        "1",
		"3mo":        "3",
		"6mo":        "5",
		"1y":         "7",
		"2y":         "9",
		"3y":         "1,2,3,5,6,7",
		"":           "1,2,3,5,6,7",
		"bad-window": "1,2,3,5,6,7",
	} {
		if got := soldFlagsFor(in); got != want {
			t.Fatalf("soldFlagsFor(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRedfinPromotedOptsFromFlags(t *testing.T) {
	opts, err := optsFromFlags(&homesFlags{
		regionSlug: "city/30772/TX/Austin",
		status:     "sold",
		pType:      "house,condo",
		bedsMin:    3,
		bathsMin:   2.5,
		priceMin:   400000,
		priceMax:   900000,
		sqftMin:    1000,
		sqftMax:    3000,
		yearMin:    1990,
		yearMax:    2026,
		lotMin:     5000,
		schoolsMin: 7,
		polygon:    "30 -97,31 -98",
		page:       -2,
		limit:      999,
		sort:       "price-asc",
		soldWindow: "1y",
	})
	if err != nil {
		t.Fatalf("optsFromFlags rich case: %v", err)
	}
	if opts.RegionID != 30772 || opts.RegionType != 6 || opts.PageNumber != 1 || opts.NumHomes != 350 || opts.SoldFlags != "7" {
		t.Fatalf("unexpected opts: %+v", opts)
	}
	if _, err := optsFromFlags(&homesFlags{regionID: 1, status: "invalid"}); err == nil {
		t.Fatal("invalid status should error")
	}
	if _, err := optsFromFlags(&homesFlags{regionID: 1, status: "active", pType: "castle"}); err == nil {
		t.Fatal("invalid property type should error")
	}
	if _, err := optsFromFlags(&homesFlags{regionID: 1, status: "sold", soldWindow: "12mo"}); err == nil {
		t.Fatal("invalid sold-window should error")
	}
	if _, err := optsFromFlags(&homesFlags{regionSlug: "city/not-a-number/TX/Austin", status: "active"}); err == nil {
		t.Fatal("invalid region slug should error")
	}
	if _, err := optsFromFlags(&homesFlags{status: "active"}); err == nil {
		t.Fatal("missing region should error")
	}
	opts, err = optsFromFlags(&homesFlags{regionID: 9, status: "sold", sf: "raw-sf", soldWindow: "12mo"})
	if err != nil {
		t.Fatalf("raw sf should bypass invalid sold-window: %v", err)
	}
	if opts.SoldFlags != "raw-sf" {
		t.Fatalf("raw sf precedence failed: %+v", opts)
	}
}

func TestRedfinPromotedPrintDryRunGet(t *testing.T) {
	cmd := &cobra.Command{}
	var stderr bytes.Buffer
	cmd.SetErr(&stderr)
	printDryRunGet(cmd, "/stingray/api/gis", map[string]string{"z": "last", "a": "first"})
	if got := stderr.String(); got != "would GET: /stingray/api/gis?a=first&z=last\n" {
		t.Fatalf("dry-run output = %q", got)
	}
}

func TestRedfinPromotedRunHomesSearch(t *testing.T) {
	srv, cleanup := withRedfinPromotedServer(t, newPromotedMockMux(t))
	defer cleanup()
	_ = srv
	flags := &rootFlags{noCache: true, configPath: os.Getenv("REDFIN_CONFIG")}

	rows, err := runHomesSearch(&cobra.Command{}, flags, redfin.SearchOptions{RegionID: 30772, RegionType: 6, NumHomes: 5}, false)
	if err != nil {
		t.Fatalf("runHomesSearch single page: %v", err)
	}
	if len(rows) != 1 || rows[0].Address.City != "Austin" {
		t.Fatalf("unexpected rows: %+v", rows)
	}

	_, cleanupAll := withRedfinPromotedServer(t, newPromotedMockMux(t))
	defer cleanupAll()
	flags = &rootFlags{noCache: true, configPath: os.Getenv("REDFIN_CONFIG")}
	rows, err = runHomesSearch(&cobra.Command{}, flags, redfin.SearchOptions{RegionID: 30772, RegionType: 6, NumHomes: 1}, true)
	if err != nil {
		t.Fatalf("runHomesSearch all: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("paginated run should keep first page result, got %d", len(rows))
	}
}

func TestRedfinPromotedRunHomesSearchErrors(t *testing.T) {
	errorMux := http.NewServeMux()
	errorMux.HandleFunc("/stingray/api/gis", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusNotFound)
	})
	_, cleanup := withRedfinPromotedServer(t, errorMux)
	defer cleanup()
	flags := &rootFlags{noCache: true, configPath: os.Getenv("REDFIN_CONFIG")}
	if _, err := runHomesSearch(&cobra.Command{}, flags, redfin.SearchOptions{RegionID: 30772, RegionType: 6}, false); err == nil {
		t.Fatal("expected API error")
	}

	badCfg := filepath.Join(t.TempDir(), "bad.toml")
	if err := os.WriteFile(badCfg, []byte("base_url = ["), 0o600); err != nil {
		t.Fatalf("write bad config: %v", err)
	}
	if _, err := runHomesSearch(&cobra.Command{}, &rootFlags{configPath: badCfg}, redfin.SearchOptions{RegionID: 1, RegionType: 6}, false); err == nil {
		t.Fatal("expected config error")
	}

	parseMux := http.NewServeMux()
	parseMux.HandleFunc("/stingray/api/gis", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "{}&&not-json")
	})
	_, cleanupParse := withRedfinPromotedServer(t, parseMux)
	defer cleanupParse()
	rows, err := runHomesSearch(&cobra.Command{}, &rootFlags{configPath: os.Getenv("REDFIN_CONFIG"), noCache: true}, redfin.SearchOptions{RegionID: 30772, RegionType: 6}, false)
	if err != nil {
		t.Fatalf("parse errors should warn and stop, not fail: %v", err)
	}
	if len(rows) != 0 {
		t.Fatalf("parse-error rows = %d, want 0", len(rows))
	}
}

func TestRedfinPromotedHomesCommand(t *testing.T) {
	_, cleanup := withRedfinPromotedServer(t, newPromotedMockMux(t))
	defer cleanup()

	_, stderr, err := runRedfinPromotedCmd(t, "homes", "--dry-run", "--data-source", "live")
	if err != nil {
		t.Fatalf("homes dry-run missing region: %v", err)
	}
	if !strings.Contains(stderr, "region required") {
		t.Fatalf("dry-run missing region stderr = %q", stderr)
	}

	_, _, err = runRedfinPromotedCmd(t, "homes", "--dry-run", "--status", "bogus", "--data-source", "live")
	if err == nil {
		t.Fatal("invalid status should error even in dry-run")
	}

	_, stderr, err = runRedfinPromotedCmd(t, "homes", "--region-id", "30772", "--region-type", "6", "--status", "sold", "--sold-window", "1y", "--dry-run", "--data-source", "live")
	if err != nil {
		t.Fatalf("homes dry-run with region: %v", err)
	}
	if !strings.Contains(stderr, "sf=7") {
		t.Fatalf("dry-run stderr missing sf=7: %q", stderr)
	}

	stdout, _, err := runRedfinPromotedCmd(t, "homes", "--region-id", "30772", "--region-type", "6", "--json", "--no-cache", "--data-source", "live")
	if err != nil {
		t.Fatalf("homes live: %v", err)
	}
	if !strings.Contains(stdout, `"city": "Austin"`) {
		t.Fatalf("homes output missing Austin: %s", stdout)
	}

	errorMux := http.NewServeMux()
	errorMux.HandleFunc("/stingray/api/gis", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "missing", http.StatusNotFound)
	})
	_, cleanupErr := withRedfinPromotedServer(t, errorMux)
	defer cleanupErr()
	if _, _, err := runRedfinPromotedCmd(t, "homes", "--region-id", "30772", "--region-type", "6", "--json", "--no-cache", "--data-source", "live"); err == nil {
		t.Fatal("homes live API error should fail")
	}
}

func TestRedfinPromotedListingHelpers(t *testing.T) {
	cases := map[string]string{
		"": "",
		"https://www.redfin.com/TX/Austin/123-Main/home/101?utm=x":   "/TX/Austin/123-Main/home/101",
		"/TX/Austin/123-Main/home/101":                               "/TX/Austin/123-Main/home/101",
		"TX/Austin/123-Main/home/101":                                "/TX/Austin/123-Main/home/101",
		" http://www.redfin.com/TX/Austin/123-Main/home/101#photos ": "/TX/Austin/123-Main/home/101",
	}
	for in, want := range cases {
		if got := extractPathFromArg(in); got != want {
			t.Fatalf("extractPathFromArg(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRedfinPromotedListingCommand(t *testing.T) {
	_, cleanup := withRedfinPromotedServer(t, newPromotedMockMux(t))
	defer cleanup()

	if stdout, _, err := runRedfinPromotedCmd(t, "listing"); err != nil || !strings.Contains(stdout, "Resolve a Redfin listing URL") {
		t.Fatalf("listing help stdout=%q err=%v", stdout, err)
	}
	stdout, _, err := runRedfinPromotedCmd(t, "listing", "/TX/Austin/123-Main/home/101", "--dry-run")
	if err != nil || stdout != "" {
		t.Fatalf("listing dry-run stdout=%q err=%v", stdout, err)
	}
	if _, _, err := runRedfinPromotedCmd(t, "listing", " "); err == nil {
		t.Fatal("empty listing path should error")
	}
	stdout, _, err = runRedfinPromotedCmd(t, "listing", "/TX/Austin/123-Main/home/101", "--json", "--no-cache")
	if err != nil {
		t.Fatalf("listing live: %v", err)
	}
	if !strings.Contains(stdout, `"price": 510000`) || !strings.Contains(stdout, `"/TX/Austin/123-Main/home/101"`) {
		t.Fatalf("listing output missing merged fields: %s", stdout)
	}

	oldUpsert := upsertListingHome
	upsertListingHome = func(*store.Store, redfin.Listing) error {
		return errors.New("upsert failed")
	}
	defer func() { upsertListingHome = oldUpsert }()
	if _, _, err := runRedfinPromotedCmd(t, "listing", "/TX/Austin/123-Main/home/101", "--json", "--no-cache"); err != nil {
		t.Fatalf("listing should warn, not fail, on cache upsert error: %v", err)
	}
}

func TestRedfinPromotedListingCommandWarningsAndErrors(t *testing.T) {
	warnMux := http.NewServeMux()
	warnMux.HandleFunc("/stingray/api/home/details/initialInfo", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, redfinInitialPayload("/TX/Austin/ok/home/101"))
	})
	warnMux.HandleFunc("/stingray/api/home/details/aboveTheFold", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "forbidden", http.StatusForbidden)
	})
	warnMux.HandleFunc("/stingray/api/home/details/belowTheFold", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "forbidden", http.StatusForbidden)
	})
	_, cleanup := withRedfinPromotedServer(t, warnMux)
	defer cleanup()
	stdout, _, err := runRedfinPromotedCmd(t, "listing", "/TX/Austin/ok/home/101", "--json", "--no-cache")
	if err != nil {
		t.Fatalf("listing should tolerate above/below errors: %v", err)
	}
	if !strings.Contains(stdout, `"property_id": 101`) {
		t.Fatalf("listing warning output missing initial info: %s", stdout)
	}

	errorMux := http.NewServeMux()
	errorMux.HandleFunc("/stingray/api/home/details/initialInfo", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "down", http.StatusNotFound)
	})
	_, cleanup2 := withRedfinPromotedServer(t, errorMux)
	defer cleanup2()
	if _, _, err := runRedfinPromotedCmd(t, "listing", "/TX/Austin/fail/home/101", "--json", "--no-cache"); err == nil {
		t.Fatal("initialInfo error should fail")
	}

	badCfg := filepath.Join(t.TempDir(), "bad.toml")
	if err := os.WriteFile(badCfg, []byte("base_url = ["), 0o600); err != nil {
		t.Fatalf("write bad config: %v", err)
	}
	oldConfig, hadConfig := os.LookupEnv("REDFIN_CONFIG")
	_ = os.Setenv("REDFIN_CONFIG", badCfg)
	defer restoreRedfinEnv("REDFIN_CONFIG", oldConfig, hadConfig)
	if _, _, err := runRedfinPromotedCmd(t, "listing", "/TX/Austin/fail/home/101", "--json"); err == nil {
		t.Fatal("bad config should fail")
	}
}

func TestRedfinPromotedMarketFunctions(t *testing.T) {
	if got := marketDryRunPath(30772, 6, 0); got != "/stingray/api/region/6/30772/24/aggregate-trends" {
		t.Fatalf("marketDryRunPath default = %q", got)
	}
	if got := marketDryRunPath(30772, 6, 12); got != "/stingray/api/region/6/30772/12/aggregate-trends" {
		t.Fatalf("marketDryRunPath explicit = %q", got)
	}
	_, cleanup := withRedfinPromotedServer(t, newPromotedMockMux(t))
	defer cleanup()
	rows, err := fetchMarketTrends(&rootFlags{configPath: os.Getenv("REDFIN_CONFIG"), noCache: true}, 30772, 6, 0, "Austin")
	if err != nil {
		t.Fatalf("fetchMarketTrends default period: %v", err)
	}
	if len(rows) == 0 || rows[0].Region != "Austin" {
		t.Fatalf("unexpected trends rows: %+v", rows)
	}
}

func TestRedfinPromotedMarketFunctionErrors(t *testing.T) {
	errorMux := http.NewServeMux()
	errorMux.HandleFunc("/stingray/api/region/6/30772/24/aggregate-trends", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "down", http.StatusNotFound)
	})
	_, cleanup := withRedfinPromotedServer(t, errorMux)
	defer cleanup()
	if _, err := fetchMarketTrends(&rootFlags{configPath: os.Getenv("REDFIN_CONFIG"), noCache: true}, 30772, 6, 0, "Austin"); err == nil {
		t.Fatal("fetchMarketTrends API error expected")
	}
	badCfg := filepath.Join(t.TempDir(), "bad.toml")
	if err := os.WriteFile(badCfg, []byte("base_url = ["), 0o600); err != nil {
		t.Fatalf("write bad config: %v", err)
	}
	if _, err := fetchMarketTrends(&rootFlags{configPath: badCfg}, 30772, 6, 0, "Austin"); err == nil {
		t.Fatal("fetchMarketTrends config error expected")
	}
}

func TestRedfinPromotedMarketCommand(t *testing.T) {
	_, cleanup := withRedfinPromotedServer(t, newPromotedMockMux(t))
	defer cleanup()

	stdout, _, err := runRedfinPromotedCmd(t, "market", "--dry-run")
	if err != nil || !strings.Contains(stdout, "/stingray/api/region/6/0/24/aggregate-trends") {
		t.Fatalf("market no-args dry-run stdout=%q err=%v", stdout, err)
	}
	stdout, _, err = runRedfinPromotedCmd(t, "market")
	if err != nil || !strings.Contains(stdout, "Resolve a region") {
		t.Fatalf("market help stdout=%q err=%v", stdout, err)
	}
	stdout, _, err = runRedfinPromotedCmd(t, "market", "city/not-an-id/TX/Austin", "--dry-run")
	if err != nil || !strings.Contains(stdout, "/stingray/api/region/6/0/24/aggregate-trends") {
		t.Fatalf("market bad slug dry-run stdout=%q err=%v", stdout, err)
	}
	if _, _, err := runRedfinPromotedCmd(t, "market", "city/not-an-id/TX/Austin"); err == nil {
		t.Fatal("market bad slug should error without dry-run")
	}
	_, stderr, err := runRedfinPromotedCmd(t, "market", "city/30772/TX/Austin", "--period", "12", "--dry-run")
	if err != nil || !strings.Contains(stderr, "/stingray/api/region/6/30772/12/aggregate-trends") {
		t.Fatalf("market valid dry-run stderr=%q err=%v", stderr, err)
	}
	stdout, _, err = runRedfinPromotedCmd(t, "market", "30772:6", "--period", "12", "--json", "--no-cache")
	if err != nil {
		t.Fatalf("market live: %v", err)
	}
	if !strings.Contains(stdout, `"metric": "median_list"`) {
		t.Fatalf("market output missing trend rows: %s", stdout)
	}
}
