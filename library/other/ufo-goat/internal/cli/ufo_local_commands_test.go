// Copyright 2026 yattalo. Licensed under Apache-2.0. See LICENSE.
// Manual tests for UFO Goat local read commands. The gate uses a seeded
// temporary SQLite store, never the public manifest or war.gov downloads.

package cli

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mvanhorn/printing-press-library/library/other/ufo-goat/internal/store"
)

func runUFOCmd(t *testing.T, args ...string) (stdout string, stderr string, err error) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	if _, ok := os.LookupEnv("UFO_CONFIG"); !ok {
		t.Setenv("UFO_CONFIG", filepath.Join(t.TempDir(), "missing-config.toml"))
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

func withFakeUFOTTY(t *testing.T) func() {
	t.Helper()
	prev := isTerminal
	isTerminal = func(io.Writer) bool { return true }
	return func() { isTerminal = prev }
}

func seedUFODB(t *testing.T) string {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "ufo.db")
	db, err := store.OpenWithContext(context.Background(), dbPath)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer db.Close()
	if err := db.EnsureUFOSchema(); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}

	files := []store.UFOFile{
		{
			ID:               "apollo-pdf-0001",
			Title:            "Apollo Ranch File",
			Type:             "PDF",
			Agency:           "FBI",
			ReleaseDate:      "2026-01-01",
			IncidentDate:     "1947-07-08",
			ParsedDate:       "1947-07-08",
			IncidentLocation: "Roswell, New Mexico",
			Description:      "Radar witness packet with redactions",
			Redacted:         true,
			DownloadURL:      "https://example.test/apollo.pdf",
			VideoPairing:     "Phoenix Lights Video",
		},
		{
			ID:               "phoenix-vid-0002",
			Title:            "Phoenix Lights Video",
			Type:             "VID",
			Agency:           "DoD",
			ReleaseDate:      "2026-01-02",
			IncidentDate:     "1997-03-13",
			ParsedDate:       "1997-03-13",
			IncidentLocation: "Phoenix, Arizona",
			Description:      "Video record with matching PDF",
			DownloadURL:      "https://example.test/phoenix.mp4",
			DVIDSVideoID:     "DVIDS-123",
			VideoTitle:       "Phoenix Lights DVIDS Clip",
			PDFPairing:       "Apollo Ranch File",
		},
		{
			ID:               "apollo-img-0003",
			Title:            "Apollo Field Image",
			Type:             "IMG",
			Agency:           "NASA",
			ReleaseDate:      "2026-01-03",
			IncidentDate:     "",
			ParsedDate:       "",
			IncidentLocation: "",
			Description:      "Image record for fallback branches",
			DownloadURL:      "https://example.test/apollo.jpg",
		},
	}
	for i := 4; i <= 28; i++ {
		files = append(files, store.UFOFile{
			ID:               "bulk-file-" + leftPad2(i),
			Title:            "Bulk Archive File " + leftPad2(i),
			Type:             "PDF",
			Agency:           "State",
			ReleaseDate:      "2026-02-01",
			IncidentDate:     "1952-07-19",
			ParsedDate:       "1952-07-19",
			IncidentLocation: "Washington, DC",
			Description:      "Bulk fixture record",
			DownloadURL:      "https://example.test/bulk.pdf",
		})
	}
	if _, err := db.UpsertUFOFileBatch(files); err != nil {
		t.Fatalf("upsert files: %v", err)
	}
	if err := db.RebuildFTS(); err != nil {
		t.Fatalf("rebuild fts: %v", err)
	}
	_ = db.SaveSyncState("files", "", len(files))
	return dbPath
}

func seedUFODBWithoutPairsOrLocations(t *testing.T) string {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "ufo-empty-facets.db")
	db, err := store.OpenWithContext(context.Background(), dbPath)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer db.Close()
	if err := db.EnsureUFOSchema(); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}
	if _, err := db.UpsertUFOFileBatch([]store.UFOFile{{
		ID:          "nopair-pdf-0001",
		Title:       "No Pair File",
		Type:        "PDF",
		Agency:      "NASA",
		ReleaseDate: "2026-01-01",
		Description: "No location or pairing data",
	}}); err != nil {
		t.Fatalf("upsert no-pair file: %v", err)
	}
	_ = db.SaveSyncState("files", "", 1)
	return dbPath
}

func seedUFODBWithoutSyncState(t *testing.T) string {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "ufo-no-sync-state.db")
	db, err := store.OpenWithContext(context.Background(), dbPath)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer db.Close()
	if err := db.EnsureUFOSchema(); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}
	if _, err := db.UpsertUFOFileBatch([]store.UFOFile{{
		ID:               "fresh-file-0001",
		Title:            "Fresh File",
		Type:             "PDF",
		Agency:           "NASA",
		ParsedDate:       "2026-01-01",
		IncidentLocation: "Cape Canaveral",
	}}); err != nil {
		t.Fatalf("upsert fresh file: %v", err)
	}
	return dbPath
}

func seedUFODBOldFiles(t *testing.T) string {
	t.Helper()
	dbPath := seedUFODB(t)
	db, err := store.OpenWithContext(context.Background(), dbPath)
	if err != nil {
		t.Fatalf("reopen old store: %v", err)
	}
	defer db.Close()
	if _, err := db.DB().Exec(`UPDATE files SET synced_at = '2000-01-01T00:00:00Z'`); err != nil {
		t.Fatalf("backdate synced_at: %v", err)
	}
	return dbPath
}

func seedUFOFallbackPairsDB(t *testing.T) string {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "ufo-fallback-pairs.db")
	db, err := store.OpenWithContext(context.Background(), dbPath)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer db.Close()
	if err := db.EnsureUFOSchema(); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}
	if _, err := db.UpsertUFOFileBatch([]store.UFOFile{
		{ID: "fallback-vid-1", Type: "VID", Agency: "DoD", PDFPairing: "Ghost PDF"},
		{ID: "fallback-pdf-1", Type: "PDF", Agency: "DoD", VideoPairing: "Ghost Video"},
	}); err != nil {
		t.Fatalf("upsert fallback pairs: %v", err)
	}
	_ = db.SaveSyncState("files", "", 2)
	return dbPath
}

func leftPad2(n int) string {
	if n < 10 {
		return "0" + string(rune('0'+n))
	}
	return string(rune('0'+n/10)) + string(rune('0'+n%10))
}

func TestUFOLocalCommands_ParentRegistersCommands(t *testing.T) {
	var flags rootFlags
	root := newRootCmd(&flags)
	for _, path := range [][]string{
		{"files"},
		{"files", "list"},
		{"files", "search"},
		{"files", "get"},
		{"search"},
		{"timeline"},
		{"pairs"},
		{"new"},
		{"locations"},
		{"agencies"},
	} {
		cmd, _, err := root.Find(path)
		if err != nil || cmd == nil {
			t.Fatalf("root.Find(%v) = cmd=%v err=%v", path, cmd, err)
		}
	}
}

func TestUFOFilesList_LocalStoreFormatsAndErrors(t *testing.T) {
	dbPath := seedUFODB(t)
	stdout, _, err := runUFOCmd(t, "files", "list", "--db", dbPath, "--json", "--select", "id,title", "--agency", "FBI", "--type", "PDF", "--location", "Roswell", "--after", "1940-01-01", "--before", "1950-01-01", "--redacted", "--limit", "1")
	if err != nil {
		t.Fatalf("files list json: %v", err)
	}
	if !strings.Contains(stdout, "apollo-pdf-0001") || !strings.Contains(stdout, "Apollo Ranch File") {
		t.Fatalf("files list json stdout = %s", stdout)
	}

	stdout, _, err = runUFOCmd(t, "files", "list", "--db", dbPath, "--csv", "--limit", "2")
	if err != nil {
		t.Fatalf("files list csv: %v", err)
	}
	if !strings.Contains(stdout, "id") || !strings.Contains(stdout, "apollo-pdf-0001") {
		t.Fatalf("files list csv stdout = %s", stdout)
	}

	restore := withFakeUFOTTY(t)
	stdout, _, err = runUFOCmd(t, "files", "list", "--db", dbPath)
	restore()
	if err != nil {
		t.Fatalf("files list table: %v", err)
	}
	if !strings.Contains(stdout, "Apollo Ranch File") {
		t.Fatalf("files list table stdout = %s", stdout)
	}

	stdout, _, err = runUFOCmd(t, "files", "list", "--db", dbPath, "--agency", "Unknown")
	if err != nil {
		t.Fatalf("files list no-match: %v", err)
	}
	if !strings.Contains(stdout, "No files match") {
		t.Fatalf("files list no-match stdout = %s", stdout)
	}

	empty := filepath.Join(t.TempDir(), "empty.db")
	if _, _, err = runUFOCmd(t, "files", "list", "--db", empty); err == nil || !strings.Contains(err.Error(), "no files in local store") {
		t.Fatalf("files list empty err = %v", err)
	}

	stdout, _, err = runUFOCmd(t, "files", "list", "--db", dbPath, "--json", "--compact", "--limit", "1")
	if err != nil {
		t.Fatalf("files list compact: %v", err)
	}
	if !strings.Contains(stdout, "apollo-pdf-0001") {
		t.Fatalf("files list compact stdout = %s", stdout)
	}
}

func TestUFOFilesSearch_LocalStoreFormatsAndErrors(t *testing.T) {
	dbPath := seedUFODB(t)
	if _, _, err := runUFOCmd(t, "files", "search", "--db", dbPath); err == nil {
		t.Fatalf("files search without query err = nil")
	}

	stdout, _, err := runUFOCmd(t, "files", "search", "--db", dbPath, "--json", "--select", "id,title", "Apollo")
	if err != nil {
		t.Fatalf("files search json: %v", err)
	}
	if !strings.Contains(stdout, "apollo-pdf-0001") {
		t.Fatalf("files search json stdout = %s", stdout)
	}

	restore := withFakeUFOTTY(t)
	stdout, _, err = runUFOCmd(t, "files", "search", "--db", dbPath, "--csv", "Apollo")
	restore()
	if err != nil {
		t.Fatalf("files search csv: %v", err)
	}
	if !strings.Contains(stdout, "id") {
		t.Fatalf("files search csv stdout = %s", stdout)
	}

	restore = withFakeUFOTTY(t)
	stdout, _, err = runUFOCmd(t, "search", "--db", dbPath, "--limit", "2", "Apollo")
	restore()
	if err != nil {
		t.Fatalf("search shortcut table: %v", err)
	}
	if !strings.Contains(stdout, "Apollo Ranch File") {
		t.Fatalf("search shortcut stdout = %s", stdout)
	}

	stdout, _, err = runUFOCmd(t, "files", "search", "--db", dbPath, "no-such-token")
	if err != nil {
		t.Fatalf("files search no-match: %v", err)
	}
	if !strings.Contains(stdout, "No files match") {
		t.Fatalf("files search no-match stdout = %s", stdout)
	}

	stdout, _, err = runUFOCmd(t, "files", "search", "--db", dbPath, "--json", "--compact", "Apollo")
	if err != nil {
		t.Fatalf("files search compact: %v", err)
	}
	if !strings.Contains(stdout, "apollo-pdf-0001") {
		t.Fatalf("files search compact stdout = %s", stdout)
	}
}

func TestUFOFilesGet_LocalStoreFormatsAndErrors(t *testing.T) {
	dbPath := seedUFODB(t)
	stdout, _, err := runUFOCmd(t, "files", "get", "--db", dbPath, "--json", "--select", "id,title", "apollo-pdf-0001")
	if err != nil {
		t.Fatalf("files get json: %v", err)
	}
	if !strings.Contains(stdout, "apollo-pdf-0001") {
		t.Fatalf("files get json stdout = %s", stdout)
	}

	restore := withFakeUFOTTY(t)
	stdout, _, err = runUFOCmd(t, "files", "get", "--db", dbPath, "Phoenix")
	restore()
	if err != nil {
		t.Fatalf("files get human: %v", err)
	}
	if !strings.Contains(stdout, "Phoenix Lights Video") || !strings.Contains(stdout, "Download:") {
		t.Fatalf("files get human stdout = %s", stdout)
	}

	restore = withFakeUFOTTY(t)
	stdout, _, err = runUFOCmd(t, "files", "get", "--db", dbPath, "apollo-pdf")
	restore()
	if err != nil {
		t.Fatalf("files get human pdf: %v", err)
	}
	if !strings.Contains(stdout, "Video Pairing") {
		t.Fatalf("files get human pdf stdout = %s", stdout)
	}

	if _, _, err = runUFOCmd(t, "files", "get", "--db", dbPath, "missing"); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("files get missing err = %v", err)
	}

	stdout, _, err = runUFOCmd(t, "files", "get", "--db", dbPath, "--json", "--compact", "apollo-pdf")
	if err != nil {
		t.Fatalf("files get compact partial id: %v", err)
	}
	if !strings.Contains(stdout, "apollo-pdf-0001") {
		t.Fatalf("files get compact stdout = %s", stdout)
	}
}

func TestUFOTimelinePairsLocationsAgenciesAndNew(t *testing.T) {
	dbPath := seedUFODB(t)
	jsonCases := [][]string{
		{"timeline", "--db", dbPath, "--json", "--select", "id,title", "--after", "1940-01-01", "--before", "2000-01-01"},
		{"timeline", "--db", dbPath, "--json", "--compact"},
		{"pairs", "--db", dbPath, "--json", "--select", "video_title,pdf_title"},
		{"locations", "--db", dbPath, "--json", "--select", "location,count"},
		{"agencies", "--db", dbPath, "--json", "--select", "agency,count"},
		{"new", "--db", dbPath, "--json", "--select", "id,title", "--since", "1h"},
		{"new", "--db", dbPath, "--json"},
		{"new", "--db", dbPath, "--json", "--compact", "--since", "1h"},
	}
	for _, args := range jsonCases {
		stdout, _, err := runUFOCmd(t, args...)
		if err != nil {
			t.Fatalf("%v json: %v", args, err)
		}
		if !strings.Contains(stdout, "{") && !strings.Contains(stdout, "[") {
			t.Fatalf("%v json stdout = %s", args, stdout)
		}
	}

	humanCases := [][]string{
		{"timeline", "--db", dbPath, "--after", "1940-01-01", "--before", "2000-01-01"},
		{"pairs", "--db", dbPath},
		{"locations", "--db", dbPath},
		{"agencies", "--db", dbPath},
		{"new", "--db", dbPath, "--since", "1h"},
	}
	for _, args := range humanCases {
		restore := withFakeUFOTTY(t)
		stdout, _, err := runUFOCmd(t, args...)
		restore()
		if err != nil {
			t.Fatalf("%v human: %v", args, err)
		}
		if stdout == "" {
			t.Fatalf("%v human stdout empty", args)
		}
	}

	csvCases := [][]string{
		{"locations", "--db", dbPath, "--csv"},
		{"agencies", "--db", dbPath, "--csv"},
	}
	for _, args := range csvCases {
		restore := withFakeUFOTTY(t)
		stdout, _, err := runUFOCmd(t, args...)
		restore()
		if err != nil {
			t.Fatalf("%v csv: %v", args, err)
		}
		if !strings.Contains(stdout, "count") && !strings.Contains(stdout, "agency") {
			t.Fatalf("%v csv stdout = %s", args, stdout)
		}
	}

	stdout, _, err := runUFOCmd(t, "timeline", "--db", dbPath, "--after", "2099-01-01")
	if err != nil {
		t.Fatalf("timeline no dated records: %v", err)
	}
	if !strings.Contains(stdout, "No incidents") {
		t.Fatalf("timeline no dated stdout = %s", stdout)
	}

	if _, _, err = runUFOCmd(t, "new", "--db", dbPath, "--since", "bogus"); err == nil || !strings.Contains(err.Error(), "invalid --since") {
		t.Fatalf("new invalid since err = %v", err)
	}

	stdout, _, err = runUFOCmd(t, "new", "--db", seedUFODBWithoutSyncState(t), "--json")
	if err != nil {
		t.Fatalf("new without sync state: %v", err)
	}
	if !strings.Contains(stdout, "fresh-file-0001") {
		t.Fatalf("new without sync state stdout = %s", stdout)
	}

	stdout, _, err = runUFOCmd(t, "new", "--db", seedUFODBOldFiles(t), "--since", "1h")
	if err != nil {
		t.Fatalf("new no files: %v", err)
	}
	if !strings.Contains(stdout, "No new files") {
		t.Fatalf("new no files stdout = %s", stdout)
	}

	noFacetDB := seedUFODBWithoutPairsOrLocations(t)
	for _, args := range [][]string{
		{"pairs", "--db", noFacetDB},
		{"locations", "--db", noFacetDB},
	} {
		stdout, _, err = runUFOCmd(t, args...)
		if err != nil {
			t.Fatalf("%v no data: %v", args, err)
		}
		if !strings.Contains(stdout, "No ") {
			t.Fatalf("%v no-data stdout = %s", args, stdout)
		}
	}

	restore := withFakeUFOTTY(t)
	stdout, _, err = runUFOCmd(t, "pairs", "--db", seedUFOFallbackPairsDB(t))
	restore()
	if err != nil {
		t.Fatalf("pairs fallback human: %v", err)
	}
	if !strings.Contains(stdout, "fallback") && !strings.Contains(stdout, "Ghost") {
		t.Fatalf("pairs fallback stdout = %s", stdout)
	}

	empty := filepath.Join(t.TempDir(), "empty.db")
	for _, args := range [][]string{
		{"timeline", "--db", empty},
		{"pairs", "--db", empty},
		{"locations", "--db", empty},
		{"agencies", "--db", empty},
		{"new", "--db", empty},
	} {
		if _, _, err = runUFOCmd(t, args...); err == nil || !strings.Contains(err.Error(), "no files in local store") {
			t.Fatalf("%v empty err = %v", args, err)
		}
	}
}

func TestUFOLocalCommands_DefaultDBAndOpenErrors(t *testing.T) {
	defaultDBCases := [][]string{
		{"files", "list"},
		{"files", "search", "Apollo"},
		{"files", "get", "Apollo"},
		{"timeline"},
		{"pairs"},
		{"locations"},
		{"agencies"},
		{"new"},
	}
	for _, args := range defaultDBCases {
		if _, _, err := runUFOCmd(t, args...); err == nil || (!strings.Contains(err.Error(), "no files in local store") && !strings.Contains(err.Error(), "not found")) {
			t.Fatalf("%v default db err = %v", args, err)
		}
	}

	badDB := t.TempDir()
	badDBCases := [][]string{
		{"files", "list", "--db", badDB},
		{"files", "search", "--db", badDB, "Apollo"},
		{"files", "get", "--db", badDB, "Apollo"},
		{"timeline", "--db", badDB},
		{"pairs", "--db", badDB},
		{"locations", "--db", badDB},
		{"agencies", "--db", badDB},
		{"new", "--db", badDB},
	}
	for _, args := range badDBCases {
		if _, _, err := runUFOCmd(t, args...); err == nil || !strings.Contains(err.Error(), "opening local database") {
			t.Fatalf("%v bad db err = %v", args, err)
		}
	}
}

func TestUFONewFiles_ParseSinceDuration(t *testing.T) {
	for _, value := range []string{"7d", "24h", "1w", "30m"} {
		if _, err := parseNewSinceDuration(value); err != nil {
			t.Fatalf("parseNewSinceDuration(%q): %v", value, err)
		}
	}
	for _, value := range []string{"", "soon", "1y"} {
		if _, err := parseNewSinceDuration(value); err == nil {
			t.Fatalf("parseNewSinceDuration(%q) err = nil", value)
		}
	}
}
