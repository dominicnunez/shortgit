package clone

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/dominicnunez/shortgit/internal/config"
	"github.com/dominicnunez/shortgit/internal/trust"
)

func TestBuildPlanTrustedShortName(t *testing.T) {
	t.Parallel()
	cfg := config.Default()
	cfg.GitHub.DefaultOwner = "dominicnunez"
	plan, err := BuildPlan(cfg, "/work", Options{Input: "archguard", HookOverride: trust.Automatic})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"clone", "-c", "core.hooksPath=.githooks", "--", "git@github.com:dominicnunez/archguard.git"}
	if !reflect.DeepEqual(plan.GitArgs, want) {
		t.Fatalf("GitArgs = %#v, want %#v", plan.GitArgs, want)
	}
	if !plan.Hooks.EnableHooks {
		t.Fatal("trusted default owner should enable hooks")
	}
}

func TestBuildPlanExternalPreservesGitArgs(t *testing.T) {
	t.Parallel()
	cfg := config.Default()
	cfg.GitHub.DefaultOwner = "dominicnunez"
	destination := filepath.Join("tmp", "checkout")
	plan, err := BuildPlan(cfg, "/work", Options{
		Input:        "openai/openai-go",
		Destination:  destination,
		HookOverride: trust.Automatic,
		GitArgs:      []string{"--depth", "1", "--branch", "main"},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"clone", "--depth", "1", "--branch", "main", "--", "git@github.com:openai/openai-go.git", destination}
	if !reflect.DeepEqual(plan.GitArgs, want) {
		t.Fatalf("GitArgs = %#v, want %#v", plan.GitArgs, want)
	}
	if plan.Hooks.EnableHooks {
		t.Fatal("unknown owner should not enable hooks")
	}
}

func TestBuildPlanWorkspaceOwnerDirectories(t *testing.T) {
	t.Parallel()
	cfg := config.Default()
	cfg.GitHub.DefaultOwner = "dominicnunez"
	cfg.Workspace.Root = filepath.Join("workspace", "repos")
	cfg.Workspace.UseOwnerSubdirectories = true
	plan, err := BuildPlan(cfg, "/work", Options{Input: "shortgit", HookOverride: trust.Automatic})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join("workspace", "repos", "dominicnunez", "shortgit")
	if plan.Destination != want {
		t.Fatalf("Destination = %q, want %q", plan.Destination, want)
	}
}

func TestBuildPlanExplicitURLPassThrough(t *testing.T) {
	t.Parallel()
	cfg := config.Default()
	cfg.GitHub.DefaultOwner = "dominicnunez"
	input := "https://github.com/foo/bar.git"
	plan, err := BuildPlan(cfg, "/work", Options{Input: input, HookOverride: trust.Automatic})
	if err != nil {
		t.Fatal(err)
	}
	if plan.Remote != input {
		t.Fatalf("Remote = %q, want exact input %q", plan.Remote, input)
	}
}
