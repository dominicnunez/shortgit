package trust

import (
	"testing"

	"github.com/dominicnunez/shortgit/internal/config"
	"github.com/dominicnunez/shortgit/internal/resolver"
)

func TestHookTrustPolicy(t *testing.T) {
	t.Parallel()
	cfg := config.Default()
	cfg.GitHub.DefaultOwner = "dominicnunez"
	cfg.Hooks.TrustedOwners = []string{"trusted-org"}
	tests := []struct {
		name     string
		repo     resolver.Repository
		override Override
		enabled  bool
	}{
		{"default owner", resolver.Repository{Host: "github.com", Owner: "dominicnunez", Protocol: config.ProtocolSSH}, Automatic, true},
		{"trusted org", resolver.Repository{Host: "github.com", Owner: "trusted-org", Protocol: config.ProtocolSSH}, Automatic, true},
		{"unknown owner", resolver.Repository{Host: "github.com", Owner: "openai", Protocol: config.ProtocolSSH}, Automatic, false},
		{"same owner wrong host", resolver.Repository{Host: "example.com", Owner: "dominicnunez", Protocol: config.ProtocolSSH}, Automatic, false},
		{"default owner insecure URL", resolver.Repository{Host: "github.com", Owner: "dominicnunez", ExplicitURL: "http://github.com/dominicnunez/repo.git"}, Automatic, false},
		{"default owner HTTPS URL", resolver.Repository{Host: "github.com", Owner: "dominicnunez", ExplicitURL: "https://github.com/dominicnunez/repo.git"}, Automatic, true},
		{"unknown forced", resolver.Repository{Host: "example.com", Owner: "unknown"}, ForceEnable, true},
		{"trusted disabled", resolver.Repository{Host: "github.com", Owner: "dominicnunez"}, ForceDisable, false},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if got := Evaluate(cfg, test.repo, test.override).EnableHooks; got != test.enabled {
				t.Fatalf("EnableHooks = %t, want %t", got, test.enabled)
			}
		})
	}
}
