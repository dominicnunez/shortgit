package clone

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/dominicnunez/shortgit/internal/bootstrap"
	"github.com/dominicnunez/shortgit/internal/config"
	"github.com/dominicnunez/shortgit/internal/fsutil"
	"github.com/dominicnunez/shortgit/internal/gitexec"
	"github.com/dominicnunez/shortgit/internal/resolver"
	"github.com/dominicnunez/shortgit/internal/trust"
)

type Options struct {
	Input        string
	Owner        string
	Host         string
	Protocol     config.Protocol
	HookOverride trust.Override
	Destination  string
	NoBootstrap  bool
	DryRun       bool
	GitArgs      []string
}

type Plan struct {
	Repository  resolver.Repository
	Remote      string
	Destination string
	ClonePath   string
	GitArgs     []string
	Hooks       trust.Decision
	Bootstrap   bool
}

type Result struct {
	Plan       Plan
	Inspection *bootstrap.Inspection
}

type Service struct {
	Git gitexec.Runner
}

func BuildPlan(cfg config.Config, cwd string, opts Options) (Plan, error) {
	host := opts.Host
	if host == "" {
		host = cfg.GitHub.Host
	}
	owner := opts.Owner
	if owner == "" {
		owner = cfg.GitHub.DefaultOwner
	}
	protocol := opts.Protocol
	if protocol == "" {
		protocol = cfg.GitHub.Protocol
	}
	repository, err := resolver.Resolve(opts.Input, resolver.Options{
		Host:          host,
		Owner:         owner,
		OwnerOverride: opts.Owner != "",
		Protocol:      protocol,
	})
	if err != nil {
		return Plan{}, err
	}

	destination, err := resolveDestination(cfg, repository, opts.Destination)
	if err != nil {
		return Plan{}, err
	}
	clonePath := destination
	if clonePath == "" {
		clonePath = filepath.Join(cwd, repository.Name)
	} else if !filepath.IsAbs(clonePath) {
		clonePath = filepath.Join(cwd, clonePath)
	}
	clonePath = filepath.Clean(clonePath)

	hookDecision := trust.Evaluate(cfg, repository, opts.HookOverride)
	gitArgs := []string{"clone"}
	if hookDecision.EnableHooks {
		gitArgs = append(gitArgs, "-c", "core.hooksPath="+cfg.Hooks.Path)
	}
	gitArgs = append(gitArgs, opts.GitArgs...)
	gitArgs = append(gitArgs, "--", repository.Remote())
	if destination != "" {
		gitArgs = append(gitArgs, destination)
	}

	return Plan{
		Repository:  repository,
		Remote:      repository.Remote(),
		Destination: destination,
		ClonePath:   clonePath,
		GitArgs:     gitArgs,
		Hooks:       hookDecision,
		Bootstrap:   cfg.Bootstrap.Enabled && !opts.NoBootstrap,
	}, nil
}

func (s Service) Execute(ctx context.Context, cfg config.Config, plan Plan, dryRun bool) (Result, error) {
	result := Result{Plan: plan}
	if dryRun {
		return result, nil
	}
	if plan.Destination != "" {
		parent := filepath.Dir(plan.ClonePath)
		if err := os.MkdirAll(parent, 0o755); err != nil {
			return Result{}, fmt.Errorf("create clone parent directory: %w", err)
		}
	}
	if err := s.Git.Run(ctx, plan.GitArgs...); err != nil {
		return Result{}, err
	}
	if plan.Bootstrap {
		inspection, err := bootstrap.Inspect(plan.ClonePath, cfg.Hooks.Path)
		if err != nil {
			return Result{}, fmt.Errorf("inspect cloned repository: %w", err)
		}
		result.Inspection = &inspection
	}
	return result, nil
}

func resolveDestination(cfg config.Config, repo resolver.Repository, explicit string) (string, error) {
	if explicit != "" {
		return fsutil.ExpandUser(explicit)
	}
	if cfg.Workspace.Root == "" {
		return "", nil
	}
	root, err := fsutil.ExpandUser(cfg.Workspace.Root)
	if err != nil {
		return "", err
	}
	if cfg.Workspace.UseOwnerSubdirectories && repo.Owner != "" {
		return filepath.Join(root, repo.Owner, repo.Name), nil
	}
	return filepath.Join(root, repo.Name), nil
}
