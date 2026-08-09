package trust

import (
	"fmt"
	"strings"

	"github.com/dominicnunez/shortgit/internal/config"
	"github.com/dominicnunez/shortgit/internal/resolver"
)

type Override int

const (
	Automatic Override = iota
	ForceEnable
	ForceDisable
)

type Decision struct {
	EnableHooks bool
	Reason      string
}

func Evaluate(cfg config.Config, repo resolver.Repository, override Override) Decision {
	switch override {
	case ForceEnable:
		return Decision{EnableHooks: true, Reason: "explicit --hooks"}
	case ForceDisable:
		return Decision{EnableHooks: false, Reason: "explicit --no-hooks"}
	case Automatic:
	default:
		return Decision{EnableHooks: false, Reason: "invalid hook policy override"}
	}
	if !repo.SafeForAutomaticHooks() {
		return Decision{Reason: "repository transport is not eligible for automatic hooks"}
	}

	if !strings.EqualFold(repo.Host, cfg.GitHub.Host) {
		return Decision{Reason: fmt.Sprintf("host %s is not the configured trusted host", display(repo.Host))}
	}
	if repo.Owner == "" {
		return Decision{Reason: "repository owner could not be verified"}
	}
	if cfg.Hooks.EnableForDefaultOwner && cfg.GitHub.DefaultOwner != "" && strings.EqualFold(repo.Owner, cfg.GitHub.DefaultOwner) {
		return Decision{EnableHooks: true, Reason: "configured default owner"}
	}
	for _, owner := range cfg.Hooks.TrustedOwners {
		if strings.EqualFold(repo.Owner, owner) {
			return Decision{EnableHooks: true, Reason: "configured trusted owner"}
		}
	}
	return Decision{Reason: fmt.Sprintf("owner %s is not trusted", display(repo.Owner))}
}

func display(value string) string {
	if value == "" {
		return "<unknown>"
	}
	return value
}
