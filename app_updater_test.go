package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompareSemver(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"1.8.0", "1.7.0", 1},
		{"v1.8.0", "1.8.0", 0},
		{"1.6.7", "1.7.0", -1},
		{"2.0.0", "1.9.9", 1},
		{"v1.8.1-beta", "1.8.0", 1},
	}
	for _, tc := range tests {
		if got := compareSemver(tc.a, tc.b); got != tc.want {
			t.Errorf("compareSemver(%q, %q) = %d; want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestParseSHA256FromChecksums(t *testing.T) {
	sum := sha256.Sum256([]byte("test-binary"))
	wantHash := hex.EncodeToString(sum[:])

	text := wantHash + "  OmniVideoRip.exe\n" +
		"0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef  OmniVideoRip-v1.8.0-full.zip\n"

	got := parseSHA256FromChecksums(text, "OmniVideoRip.exe")
	if got != wantHash {
		t.Fatalf("parseSHA256FromChecksums = %q; want %q", got, wantHash)
	}
	if missing := parseSHA256FromChecksums(text, "missing.exe"); missing != "" {
		t.Fatalf("expected empty hash for missing asset, got %q", missing)
	}
}

func TestReplaceRunningExecutable(t *testing.T) {
	dir := t.TempDir()
	currentExe := filepath.Join(dir, "OmniVideoRip.exe")
	stagedExe := filepath.Join(dir, ".OmniVideoRip-123.updating")

	if err := os.WriteFile(currentExe, []byte("MZold-version"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stagedExe, []byte("MZnew-version"), 0644); err != nil {
		t.Fatal(err)
	}

	if _, err := replaceRunningExecutable(currentExe, stagedExe); err != nil {
		t.Fatalf("replaceRunningExecutable failed: %v", err)
	}

	got, err := os.ReadFile(currentExe)
	if err != nil {
		t.Fatalf("read replaced exe failed: %v", err)
	}
	if string(got) != "MZnew-version" {
		t.Fatalf("replaced exe content = %q; want MZnew-version", string(got))
	}
	if _, err := os.Stat(stagedExe); !os.IsNotExist(err) {
		t.Fatalf("expected staged file to be moved, stat err = %v", err)
	}
}

func TestAutoCheckUpdateConfigPersistence(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	app := NewApp()
	if !app.GetAutoCheckUpdate() {
		t.Fatalf("expected AutoCheckUpdate to default to true")
	}

	app.SetAutoCheckUpdate(false)
	reloaded := NewApp()
	reloaded.LoadConfig()
	if reloaded.GetAutoCheckUpdate() {
		t.Fatalf("expected reloaded AutoCheckUpdate to be false")
	}
}

func TestNormalizeMixedResolutionConfigPersistence(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	app := NewApp()
	if app.GetNormalizeMixedResolution() {
		t.Fatalf("expected NormalizeMixedResolution to default to false")
	}

	app.SetNormalizeMixedResolution(true)
	reloaded := NewApp()
	reloaded.LoadConfig()
	if !reloaded.GetNormalizeMixedResolution() {
		t.Fatalf("expected reloaded NormalizeMixedResolution to be true")
	}
}

type updaterRoundTripFunc func(*http.Request) (*http.Response, error)

func (f updaterRoundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestFetchLatestAppReleaseUsesWebRedirectWithoutAPIRateLimit(t *testing.T) {
	sum := sha256.Sum256([]byte("MZfake-exe-v1.8.6"))
	wantHash := hex.EncodeToString(sum[:])

	apiCalled := false
	client := &http.Client{
		Transport: updaterRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			if req.URL.Host == "api.github.com" {
				apiCalled = true
				return &http.Response{
					StatusCode: http.StatusForbidden,
					Status:     "403 rate limit exceeded",
					Header:     make(http.Header),
					Body:       io.NopCloser(strings.NewReader(`{"message":"API rate limit exceeded"}`)),
					Request:    req,
				}, nil
			}
			if (req.Method == http.MethodGet || req.Method == http.MethodHead) && req.URL.String() == "https://github.com/player253874/OmniVideoRip/releases/latest" {
				h := make(http.Header)
				h.Set("Location", "https://github.com/player253874/OmniVideoRip/releases/tag/v1.8.6")
				return &http.Response{
					StatusCode: http.StatusFound,
					Status:     "302 Found",
					Header:     h,
					Body:       io.NopCloser(strings.NewReader("")),
					Request:    req,
				}, nil
			}
			if req.Method == http.MethodGet && req.URL.String() == "https://github.com/player253874/OmniVideoRip/releases/download/v1.8.6/SHA256SUMS.txt" {
				body := wantHash + "  OmniVideoRip.exe\n"
				return &http.Response{
					StatusCode: http.StatusOK,
					Status:     "200 OK",
					Header:     make(http.Header),
					Body:       io.NopCloser(strings.NewReader(body)),
					Request:    req,
				}, nil
			}
			return &http.Response{
				StatusCode: http.StatusNotFound,
				Status:     "404 Not Found",
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader("")),
				Request:    req,
			}, nil
		}),
	}

	info, err := fetchLatestAppRelease(context.Background(), client, "1.8.5")
	if err != nil {
		t.Fatalf("fetchLatestAppRelease failed: %v", err)
	}
	if apiCalled {
		t.Fatalf("expected web redirect path to succeed without touching api.github.com")
	}
	if !info.HasUpdate || info.LatestVersion != "1.8.6" {
		t.Fatalf("unexpected update info: %+v", info)
	}
	if info.ExpectedSHA256 != wantHash {
		t.Fatalf("expected sha256 %q, got %q", wantHash, info.ExpectedSHA256)
	}
	if info.DownloadURL != "https://github.com/player253874/OmniVideoRip/releases/download/v1.8.6/OmniVideoRip.exe" {
		t.Fatalf("unexpected download url: %q", info.DownloadURL)
	}
}
