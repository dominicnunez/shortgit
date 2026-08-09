package config

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFileStoreRoundTrip(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "config.json")
	store := FileStore{Path: path}
	cfg := Default()
	cfg.GitHub.DefaultOwner = "dominicnunez"
	cfg.Hooks.TrustedOwners = []string{"openai"}
	if err := store.Save(context.Background(), cfg); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if loaded.GitHub.DefaultOwner != cfg.GitHub.DefaultOwner || len(loaded.Hooks.TrustedOwners) != 1 {
		t.Fatalf("loaded config = %#v", loaded)
	}
}

func TestConfigRejectsCredentialFields(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "config.json")
	data := `{"github":{"host":"github.com","protocol":"ssh","token":"secret"}}`
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := (FileStore{Path: path}).Load(context.Background())
	if err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("Load() error = %v, want unknown field rejection", err)
	}
}

func TestSetTypedValues(t *testing.T) {
	t.Parallel()
	cfg := Default()
	if err := cfg.Set("hooks.trusted_owners", "openai, Example,openai"); err != nil {
		t.Fatal(err)
	}
	if got := len(cfg.Hooks.TrustedOwners); got != 2 {
		t.Fatalf("trusted owner count = %d, want 2", got)
	}
	if err := cfg.Set("github.token", "secret"); err == nil {
		t.Fatal("credential-like unknown key unexpectedly accepted")
	}
}

func TestFutureGoBootstrapFailsClosed(t *testing.T) {
	t.Parallel()
	cfg := Default()
	cfg.Bootstrap.GoModDownloadForTrustedRepos = true
	if err := cfg.Validate(); err == nil {
		t.Fatal("unimplemented command-running bootstrap should fail validation")
	}
}
