package clidist_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/eduahcb/osamu/internal/server/clidist"
)

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func setup(t *testing.T, files map[string]string) http.Handler {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	rest := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "rest") })
	return (&clidist.Dist{Dir: dir, PublicURL: "https://osamu.example/"}).Handler(rest)
}

func TestInstallScriptCarriesTheServerAddress(t *testing.T) {
	rec := get(t, setup(t, nil), "/install.sh")
	body := rec.Body.String()
	if rec.Code != 200 || !strings.HasPrefix(body, "#!/bin/sh") {
		t.Fatalf("code=%d body=%.40q", rec.Code, body)
	}
	if !strings.Contains(body, `server="https://osamu.example"`) || strings.Contains(body, `server="__OSAMU_SERVER__"`) {
		t.Fatal("the script does not carry the server address")
	}
}

func TestDownloadServesOnlyTheKnownFiles(t *testing.T) {
	h := setup(t, map[string]string{
		"osamu_linux_amd64.tar.gz": "archive",
		"checksums.txt":            "sums",
		"secret.txt":               "no",
	})
	if rec := get(t, h, "/downloads/osamu_linux_amd64.tar.gz"); rec.Code != 200 || rec.Body.String() != "archive" {
		t.Fatalf("archive: %d %q", rec.Code, rec.Body)
	}
	if rec := get(t, h, "/downloads/checksums.txt"); rec.Code != 200 || rec.Body.String() != "sums" {
		t.Fatalf("checksums: %d %q", rec.Code, rec.Body)
	}
	for _, path := range []string{"/downloads/secret.txt", "/downloads/..%2Fsecret.txt", "/downloads/osamu_darwin_arm64.tar.gz"} {
		if rec := get(t, h, path); rec.Code != http.StatusNotFound {
			t.Errorf("%s = %d, want 404", path, rec.Code)
		}
	}
}

func TestListShowsOnlyWhatExists(t *testing.T) {
	var out clidist.Listing
	rec := get(t, setup(t, map[string]string{"osamu_linux_arm64.tar.gz": "abc"}), "/api/cli")
	if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if len(out.Files) != 1 || out.Files[0].Name != "osamu_linux_arm64.tar.gz" || out.Files[0].Size != 3 || out.Checksums {
		t.Fatalf("listing = %+v", out)
	}
}

func TestWithoutADirectoryThereAreNoBuilds(t *testing.T) {
	h := (&clidist.Dist{PublicURL: "http://x"}).Handler(http.NotFoundHandler())
	rec := get(t, h, "/api/cli")
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != `{"files":[],"checksums":false,"web_url":""}` {
		t.Fatalf("list: %d %q", rec.Code, rec.Body)
	}
	if rec := get(t, h, "/downloads/osamu_linux_amd64.tar.gz"); rec.Code != http.StatusNotFound {
		t.Fatalf("download = %d, want 404", rec.Code)
	}
	if rec := get(t, h, "/install.sh"); rec.Code != 200 {
		t.Fatalf("install.sh = %d", rec.Code)
	}
}

func TestOtherRoutesGoOn(t *testing.T) {
	if rec := get(t, setup(t, nil), "/api/anything"); rec.Body.String() != "rest" {
		t.Fatalf("body = %q", rec.Body)
	}
}
