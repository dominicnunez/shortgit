package resolver

import (
	"testing"

	"github.com/dominicnunez/shortgit/internal/config"
)

func TestResolveMatrix(t *testing.T) {
	t.Parallel()
	opts := Options{Host: "github.com", Owner: "dominicnunez", Protocol: config.ProtocolSSH}
	tests := []struct {
		input  string
		remote string
		owner  string
		name   string
	}{
		{"archguard", "git@github.com:dominicnunez/archguard.git", "dominicnunez", "archguard"},
		{"archguard.git", "git@github.com:dominicnunez/archguard.git", "dominicnunez", "archguard"},
		{"dominicnunez/archguard", "git@github.com:dominicnunez/archguard.git", "dominicnunez", "archguard"},
		{"openai/openai-go", "git@github.com:openai/openai-go.git", "openai", "openai-go"},
		{"https://github.com/foo/bar.git", "https://github.com/foo/bar.git", "foo", "bar"},
		{"git@github.com:foo/bar.git", "git@github.com:foo/bar.git", "foo", "bar"},
	}
	for _, test := range tests {
		test := test
		t.Run(test.input, func(t *testing.T) {
			t.Parallel()
			repo, err := Resolve(test.input, opts)
			if err != nil {
				t.Fatalf("Resolve() error = %v", err)
			}
			if got := repo.Remote(); got != test.remote {
				t.Fatalf("Remote() = %q, want %q", got, test.remote)
			}
			if repo.Owner != test.owner || repo.Name != test.name {
				t.Fatalf("repository = %s/%s, want %s/%s", repo.Owner, repo.Name, test.owner, test.name)
			}
		})
	}
}

func TestResolveHTTPS(t *testing.T) {
	t.Parallel()
	repo, err := Resolve("shortgit", Options{Host: "github.example", Owner: "team", Protocol: config.ProtocolHTTPS})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := repo.Remote(), "https://github.example/team/shortgit.git"; got != want {
		t.Fatalf("Remote() = %q, want %q", got, want)
	}
}

func TestResolveRejectsUnsafeShorthand(t *testing.T) {
	t.Parallel()
	for _, input := range []string{"-c", "../repo", "owner/repo/extra", "owner/repo\nnext", "owner/repo;command", "owner/repo?query"} {
		if _, err := Resolve(input, Options{Host: "github.com", Owner: "owner", Protocol: config.ProtocolSSH}); err == nil {
			t.Errorf("Resolve(%q) unexpectedly succeeded", input)
		}
	}
}

func TestAutomaticHookTransportSafety(t *testing.T) {
	t.Parallel()
	tests := []struct {
		input string
		safe  bool
	}{
		{"https://github.com/owner/repo.git", true},
		{"ssh://git@github.com/owner/repo.git", true},
		{"git@github.com:owner/repo.git", true},
		{"http://github.com/owner/repo.git", false},
		{"git://github.com/owner/repo.git", false},
		{"file:///tmp/repo.git", false},
	}
	for _, test := range tests {
		repo, err := Resolve(test.input, Options{Host: "github.com", Protocol: config.ProtocolSSH})
		if err != nil {
			t.Fatalf("Resolve(%q): %v", test.input, err)
		}
		if got := repo.SafeForAutomaticHooks(); got != test.safe {
			t.Errorf("SafeForAutomaticHooks(%q) = %t, want %t", test.input, got, test.safe)
		}
	}
}
