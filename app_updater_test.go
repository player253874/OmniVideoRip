package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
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
