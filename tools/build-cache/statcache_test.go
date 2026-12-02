package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestStatDigestCacheDetectsSameSizeRapidOverwrite(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.json")
	cacheDir := filepath.Join(dir, ".cache")

	for i := 0; i < 40; i++ {
		payload := fmt.Sprintf(`{"val":"%06d"}`, i)
		if err := os.WriteFile(path, []byte(payload), 0600); err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		want := digest([]byte(payload))
		if got, _, hit := lookupStatDigest(path, info); hit && got != want {
			t.Fatalf("iteration %d: stale stat-cache hit %s != %s", i, got, want)
		}
		if stamp, ok := fileStampFromInfo(info); ok {
			storeStatDigest(path, stamp, want, cacheDir)
		}
		// Immediately after storing, unchanged file should hit with exact digest.
		info2, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if got, _, hit := lookupStatDigest(path, info2); hit && got != want {
			t.Fatalf("iteration %d: mismatched stat-cache hit %s != %s", i, got, want)
		}
	}

	saveStatDigestCache(cacheDir)
	if _, err := os.Stat(filepath.Join(cacheDir, "stat-cache-v1.json")); err != nil {
		t.Fatalf("expected persisted stat cache: %v", err)
	}

	// Verify GOPURS_VERIFY_HASHES=1 disables cache hits.
	t.Setenv("GOPURS_VERIFY_HASHES", "1")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, hit := lookupStatDigest(path, info); hit {
		t.Fatal("expected GOPURS_VERIFY_HASHES=1 to bypass stat cache")
	}
}
