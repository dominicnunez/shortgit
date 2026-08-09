package repo

import (
	"context"
	"strings"

	"github.com/dominicnunez/shortgit/internal/config"
	"github.com/dominicnunez/shortgit/internal/gitexec"
	"github.com/dominicnunez/shortgit/internal/hooks"
	"github.com/dominicnunez/shortgit/internal/project"
	"github.com/dominicnunez/shortgit/internal/resolver"
)

type Status struct {
	Root        string
	Remote      string
	OwnerRepo   string
	ProjectType string
	Hooks       hooks.Status
}

func Inspect(ctx context.Context, git gitexec.Runner, cfg config.Config) (Status, error) {
	hookStatus, err := hooks.Inspect(ctx, git, cfg.Hooks.Path)
	if err != nil {
		return Status{}, err
	}
	status := Status{Root: hookStatus.RepoRoot, ProjectType: project.Detect(hookStatus.RepoRoot), Hooks: hookStatus}
	if output, outputErr := git.Output(ctx, "config", "--get", "remote.origin.url"); outputErr == nil {
		status.Remote = strings.TrimSpace(string(output))
		if parsed, resolveErr := resolver.Resolve(status.Remote, resolver.Options{Host: cfg.GitHub.Host, Protocol: cfg.GitHub.Protocol}); resolveErr == nil {
			status.OwnerRepo = parsed.Label()
		}
	}
	return status, nil
}
