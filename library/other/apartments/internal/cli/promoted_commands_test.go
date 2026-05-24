package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mvanhorn/printing-press-library/library/other/apartments/internal/apt"
	"github.com/spf13/cobra"
)

func restoreApartmentsEnv(key, value string, had bool) {
	if had {
		_ = os.Setenv(key, value)
		return
	}
	_ = os.Unsetenv(key)
}

func withApartmentsPromotedServer(t *testing.T, h http.Handler) (*httptest.Server, func()) {
	t.Helper()
	srv := httptest.NewServer(h)
	home := t.TempDir()
	prevBase, hadBase := os.LookupEnv("APARTMENTS_BASE_URL")
	prevConfig, hadConfig := os.LookupEnv("APARTMENTS_CONFIG")
	prevHome, hadHome := os.LookupEnv("HOME")
	prevNoRefresh, hadNoRefresh := os.LookupEnv("APARTMENTS_NO_AUTO_REFRESH")
	if err := os.Setenv("APARTMENTS_BASE_URL", srv.URL); err != nil {
		t.Fatalf("set APARTMENTS_BASE_URL: %v", err)
	}
	if err := os.Setenv("APARTMENTS_CONFIG", filepath.Join(home, "missing-config.toml")); err != nil {
		t.Fatalf("set APARTMENTS_CONFIG: %v", err)
	}
	if err := os.Setenv("HOME", home); err != nil {
		t.Fatalf("set HOME: %v", err)
	}
	if err := os.Setenv("APARTMENTS_NO_AUTO_REFRESH", "1"); err != nil {
		t.Fatalf("set APARTMENTS_NO_AUTO_REFRESH: %v", err)
	}
	return srv, func() {
		srv.Close()
		restoreApartmentsEnv("APARTMENTS_BASE_URL", prevBase, hadBase)
		restoreApartmentsEnv("APARTMENTS_CONFIG", prevConfig, hadConfig)
		restoreApartmentsEnv("HOME", prevHome, hadHome)
		restoreApartmentsEnv("APARTMENTS_NO_AUTO_REFRESH", prevNoRefresh, hadNoRefresh)
	}
}

func runApartmentsPromotedCmd(t *testing.T, args ...string) (string, string, error) {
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

func apartmentsPlacardsHTML(count int) string {
	if count == 0 {
		return `<html><body><ul class="placardContainer"></ul></body></html>`
	}
	var b strings.Builder
	b.WriteString("<html><body><ul class=\"placardContainer\">")
	for i := 0; i < count; i++ {
		propertyID := "abc123"
		title := "The Domain Austin"
		if i > 0 {
			propertyID = "abc124"
			title = "The Domain Austin II"
		}
		fmt.Fprintf(&b, `<li>
    <a class="property-link placard js-placard"
       href="/the-domain-austin-tx/%s/"
       data-beds="2" data-baths="2" data-maxrent="2400"
       title="%s">%s</a>
  </li>`, propertyID, title, title)
	}
	b.WriteString("</ul></body></html>")
	return b.String()
}

func apartmentsListingHTML() string {
	return `
<html><head><title>The Domain Apartments - Austin TX</title></head>
<body itemscope itemtype="http://schema.org/ApartmentComplex">
  <meta itemprop="streetAddress" content="123 Main St" />
  <meta itemprop="addressLocality" content="Austin" />
  <meta itemprop="addressRegion" content="TX" />
  <meta itemprop="postalCode" content="78704" />
  <meta itemprop="telephone" content="555-555-1212" />
  <div data-beds="2" data-baths="2" data-maxrent="2400" data-sqft-min="950"></div>
  <ul class="amenitiesList">
    <li>Cats Allowed</li>
    <li>Dogs Allowed</li>
  </ul>
  <table>
    <tr data-name="B2" data-beds-min="2" data-baths-min="2" data-sqft-min="950"
        data-rent-min="2200" data-rent-max="2400">
      <td>Plan B2</td>
    </tr>
  </table>
</body></html>`
}

func newApartmentsPromotedMux(t *testing.T) *http.ServeMux {
	t.Helper()
	mux := http.NewServeMux()
	searchHits := 0
	mux.HandleFunc("/austin-tx/", func(w http.ResponseWriter, r *http.Request) {
		searchHits++
		if r.Method != http.MethodGet {
			t.Errorf("search method = %s, want GET", r.Method)
		}
		w.Header().Set("Content-Type", "text/html")
		if searchHits > 1 {
			_, _ = io.WriteString(w, apartmentsPlacardsHTML(0))
			return
		}
		_, _ = io.WriteString(w, apartmentsPlacardsHTML(1))
	})
	mux.HandleFunc("/austin-tx/2/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, apartmentsPlacardsHTML(0))
	})
	mux.HandleFunc("/the-domain-austin-tx/abc123/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, apartmentsListingHTML())
	})
	return mux
}

func TestApartmentsPromotedRentalsHelpers(t *testing.T) {
	rf := &rentalsFlags{
		city:     "austin",
		state:    "tx",
		zip:      "78704",
		beds:     2,
		baths:    2,
		priceMin: 1200,
		priceMax: 2400,
		pets:     "dog",
		typ:      "house",
		page:     2,
		limit:    25,
	}
	opts := rf.toOptions()
	if opts.Zip != "78704" || opts.Beds != 2 || opts.Pets != "dog" || opts.Type != "house" || opts.Page != 2 {
		t.Fatalf("unexpected options: %+v", opts)
	}
	if err := rf.validate(); err != nil {
		t.Fatalf("valid rentals flags rejected: %v", err)
	}
	for _, bad := range []*rentalsFlags{
		{city: "austin", state: "tx", pets: "ferret"},
		{city: "austin", state: "tx", typ: "villa"},
		{city: "austin", state: "tx", beds: 2, bedsMin: 1},
		{},
	} {
		if err := bad.validate(); err == nil {
			t.Fatalf("expected validation error for %+v", bad)
		}
	}
	zeroLimit := &rentalsFlags{city: "austin", state: "tx"}
	if err := zeroLimit.validate(); err != nil {
		t.Fatalf("zero limit valid flags rejected: %v", err)
	}
	if zeroLimit.limit != 60 {
		t.Fatalf("zero limit default = %d, want 60", zeroLimit.limit)
	}
	cmd := &cobra.Command{}
	addRentalsFlags(cmd, &rentalsFlags{})
	for _, name := range []string{"city", "state", "zip", "beds", "beds-min", "studio", "baths", "baths-min", "price-min", "price-max", "pets", "type", "page", "limit", "all"} {
		if cmd.Flag(name) == nil {
			t.Fatalf("flag %s not registered", name)
		}
	}
}

func TestApartmentsPromotedRentalsCommand(t *testing.T) {
	_, cleanup := withApartmentsPromotedServer(t, newApartmentsPromotedMux(t))
	defer cleanup()

	stdout, _, err := runApartmentsPromotedCmd(t, "rentals", "--city", "austin", "--state", "tx", "--beds", "2", "--price-max", "2400", "--pets", "dog", "--dry-run")
	if err != nil || !strings.Contains(stdout, "would GET: /austin-tx/2-bedrooms-under-2400-pet-friendly-dog/") {
		t.Fatalf("rentals dry-run stdout=%q err=%v", stdout, err)
	}
	if _, _, err := runApartmentsPromotedCmd(t, "rentals", "--city", "austin", "--state", "tx", "--pets", "bad"); err == nil {
		t.Fatal("rentals invalid pets should error")
	}
	stdout, _, err = runApartmentsPromotedCmd(t, "rentals", "--city", "austin", "--state", "tx", "--json", "--no-cache")
	if err != nil {
		t.Fatalf("rentals live: %v", err)
	}
	if !strings.Contains(stdout, `"title": "The Domain Austin"`) {
		t.Fatalf("rentals output missing placard: %s", stdout)
	}

	limitMux := http.NewServeMux()
	limitMux.HandleFunc("/austin-tx/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, apartmentsPlacardsHTML(2))
	})
	_, cleanupLimit := withApartmentsPromotedServer(t, limitMux)
	defer cleanupLimit()
	stdout, _, err = runApartmentsPromotedCmd(t, "rentals", "--city", "austin", "--state", "tx", "--limit", "1", "--json", "--no-cache")
	if err != nil {
		t.Fatalf("rentals limit: %v", err)
	}
	if strings.Contains(stdout, "The Domain Austin II") {
		t.Fatalf("rentals limit returned extra placard: %s", stdout)
	}
}

func TestApartmentsPromotedRentalsCommandPagingAndErrors(t *testing.T) {
	_, cleanup := withApartmentsPromotedServer(t, newApartmentsPromotedMux(t))
	defer cleanup()
	stdout, _, err := runApartmentsPromotedCmd(t, "rentals", "--city", "austin", "--state", "tx", "--all", "--limit", "5", "--json", "--no-cache")
	if err != nil {
		t.Fatalf("rentals all: %v", err)
	}
	if !strings.Contains(stdout, `"search_slug": "/austin-tx/"`) {
		t.Fatalf("rentals all output missing search slug: %s", stdout)
	}

	emptyMux := http.NewServeMux()
	emptyMux.HandleFunc("/austin-tx/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, apartmentsPlacardsHTML(0))
	})
	_, cleanupEmpty := withApartmentsPromotedServer(t, emptyMux)
	defer cleanupEmpty()
	stdout, _, err = runApartmentsPromotedCmd(t, "rentals", "--city", "austin", "--state", "tx", "--json", "--no-cache")
	if err != nil || !strings.Contains(stdout, "[]") {
		t.Fatalf("rentals empty stdout=%q err=%v", stdout, err)
	}

	errorMux := http.NewServeMux()
	errorMux.HandleFunc("/austin-tx/", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "missing", http.StatusNotFound)
	})
	_, cleanupError := withApartmentsPromotedServer(t, errorMux)
	defer cleanupError()
	if _, _, err := runApartmentsPromotedCmd(t, "rentals", "--city", "austin", "--state", "tx", "--json", "--no-cache"); err == nil {
		t.Fatal("rentals first-page API error should fail")
	}

	secondErrorMux := http.NewServeMux()
	secondErrorMux.HandleFunc("/austin-tx/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, apartmentsPlacardsHTML(1))
	})
	secondErrorMux.HandleFunc("/austin-tx/2/", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "missing", http.StatusNotFound)
	})
	_, cleanupSecond := withApartmentsPromotedServer(t, secondErrorMux)
	defer cleanupSecond()
	if _, _, err := runApartmentsPromotedCmd(t, "rentals", "--city", "austin", "--state", "tx", "--all", "--limit", "5", "--json", "--no-cache"); err != nil {
		t.Fatalf("rentals second-page API error should stop pagination without failing: %v", err)
	}

	badCfg := filepath.Join(t.TempDir(), "bad.toml")
	if err := os.WriteFile(badCfg, []byte("base_url = ["), 0o600); err != nil {
		t.Fatalf("write bad config: %v", err)
	}
	oldConfig, hadConfig := os.LookupEnv("APARTMENTS_CONFIG")
	_ = os.Setenv("APARTMENTS_CONFIG", badCfg)
	defer restoreApartmentsEnv("APARTMENTS_CONFIG", oldConfig, hadConfig)
	if _, _, err := runApartmentsPromotedCmd(t, "rentals", "--city", "austin", "--state", "tx", "--json"); err == nil {
		t.Fatal("rentals bad config should fail")
	}
}

func TestApartmentsPromotedListingCommand(t *testing.T) {
	_, cleanup := withApartmentsPromotedServer(t, newApartmentsPromotedMux(t))
	defer cleanup()

	if stdout, _, err := runApartmentsPromotedCmd(t, "listing"); err != nil || !strings.Contains(stdout, "Fetch one apartments.com listing") {
		t.Fatalf("listing help stdout=%q err=%v", stdout, err)
	}
	stdout, _, err := runApartmentsPromotedCmd(t, "listing", "the-domain-austin-tx/abc123", "--dry-run")
	if err != nil || !strings.Contains(stdout, "would GET listing") {
		t.Fatalf("listing dry-run stdout=%q err=%v", stdout, err)
	}
	if _, _, err := runApartmentsPromotedCmd(t, "listing", "http://[::1", "--json"); err == nil {
		t.Fatal("invalid listing URL should error")
	}
	stdout, _, err = runApartmentsPromotedCmd(t, "listing", "the-domain-austin-tx/abc123", "--json", "--no-cache")
	if err != nil {
		t.Fatalf("listing live path: %v", err)
	}
	if !strings.Contains(stdout, `"property_id": "abc123"`) || !strings.Contains(stdout, `"city": "Austin"`) {
		t.Fatalf("listing output missing parsed fields: %s", stdout)
	}
	stdout, _, err = runApartmentsPromotedCmd(t, "listing", "http://"+strings.TrimPrefix(os.Getenv("APARTMENTS_BASE_URL"), "http://")+"/the-domain-austin-tx/abc123", "--json", "--no-cache")
	if err != nil || !strings.Contains(stdout, `"phone": "555-555-1212"`) {
		t.Fatalf("listing full-url stdout=%q err=%v", stdout, err)
	}
}

func TestApartmentsPromotedListingFallbackAndErrors(t *testing.T) {
	listingURL := "https://www.apartments.com/the-domain-austin-tx/abc123/"
	_, cleanup := withApartmentsPromotedServer(t, http.NotFoundHandler())
	defer cleanup()
	s, err := openAptStore(context.Background())
	if err != nil {
		t.Fatalf("open apt store: %v", err)
	}
	raw, _ := json.Marshal(apt.Listing{URL: listingURL, PropertyID: "abc123", Beds: 2, Baths: 2, MaxRent: 2400})
	if _, err := apt.InsertSnapshot(s.DB(), apt.SnapshotInsert{
		ListingURL:  listingURL,
		PropertyID:  "abc123",
		SavedSearch: "/austin-tx/",
		MaxRent:     2400,
		Beds:        2,
		Baths:       2,
		Raw:         raw,
	}); err != nil {
		t.Fatalf("insert snapshot: %v", err)
	}
	_ = s.Close()
	stdout, stderr, err := runApartmentsPromotedCmd(t, "listing", listingURL, "--json", "--no-cache")
	if err != nil {
		t.Fatalf("listing fallback: %v", err)
	}
	if !strings.Contains(stderr, "Falling back") || !strings.Contains(stdout, `"max_rent": 2400`) {
		t.Fatalf("fallback stdout=%q stderr=%q", stdout, stderr)
	}

	_, cleanupNoFallback := withApartmentsPromotedServer(t, http.NotFoundHandler())
	defer cleanupNoFallback()
	if _, _, err := runApartmentsPromotedCmd(t, "listing", "missing-austin-tx/nope", "--json", "--no-cache"); err == nil {
		t.Fatal("listing with no fallback should fail")
	}

	badCfg := filepath.Join(t.TempDir(), "bad.toml")
	if err := os.WriteFile(badCfg, []byte("base_url = ["), 0o600); err != nil {
		t.Fatalf("write bad config: %v", err)
	}
	oldConfig, hadConfig := os.LookupEnv("APARTMENTS_CONFIG")
	_ = os.Setenv("APARTMENTS_CONFIG", badCfg)
	defer restoreApartmentsEnv("APARTMENTS_CONFIG", oldConfig, hadConfig)
	if _, _, err := runApartmentsPromotedCmd(t, "listing", "the-domain-austin-tx/abc123", "--json"); err == nil {
		t.Fatal("listing bad config should fail")
	}
}
