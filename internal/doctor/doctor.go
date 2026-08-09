package doctor

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/dominicnunez/shortgit/internal/config"
	"github.com/dominicnunez/shortgit/internal/fsutil"
)

type Status string

const (
	Pass Status = "PASS"
	Warn Status = "WARN"
	Fail Status = "FAIL"
)

type Check struct {
	Status Status
	Name   string
	Detail string
}

type Probe interface {
	LookPath(file string) (string, error)
	Output(ctx context.Context, name string, args ...string) ([]byte, error)
}

type OSProbe struct{}

func (OSProbe) LookPath(file string) (string, error) {
	return exec.LookPath(file)
}

func (OSProbe) Output(ctx context.Context, name string, args ...string) ([]byte, error) {
	return exec.CommandContext(ctx, name, args...).CombinedOutput()
}

func Run(ctx context.Context, cfg config.Config, configPath string, probe Probe) []Check {
	checks := []Check{{Status: Pass, Name: "config", Detail: configPath}}
	if err := cfg.Validate(); err != nil {
		checks[0] = Check{Status: Fail, Name: "config", Detail: err.Error()}
	}

	if gitPath, err := probe.LookPath("git"); err != nil {
		checks = append(checks, Check{Status: Fail, Name: "git", Detail: "real git executable not found"})
	} else if output, outputErr := probe.Output(ctx, gitPath, "--version"); outputErr != nil {
		checks = append(checks, Check{Status: Fail, Name: "git", Detail: "unable to run git --version"})
	} else {
		checks = append(checks, Check{Status: Pass, Name: "git", Detail: strings.TrimSpace(string(output))})
	}

	if cfg.GitHub.DefaultOwner == "" {
		checks = append(checks, Check{Status: Warn, Name: "default owner", Detail: "set github.default_owner to use short names"})
	} else {
		checks = append(checks, Check{Status: Pass, Name: "default owner", Detail: cfg.GitHub.DefaultOwner})
	}

	if cfg.GitHub.Protocol == config.ProtocolSSH {
		sshPath, err := probe.LookPath("ssh")
		if err != nil {
			checks = append(checks, Check{Status: Warn, Name: "ssh", Detail: "ssh not on PATH; Git may still provide its own SSH transport"})
		} else if _, outputErr := probe.Output(ctx, sshPath, "-G", cfg.GitHub.Host); outputErr != nil {
			checks = append(checks, Check{Status: Warn, Name: "ssh", Detail: "ssh found, but basic configuration lookup failed"})
		} else {
			checks = append(checks, Check{Status: Pass, Name: "ssh", Detail: sshPath})
		}
	}

	if cfg.GitHub.Protocol == config.ProtocolHTTPS && strings.EqualFold(cfg.GitHub.Host, "github.com") {
		ghPath, err := probe.LookPath("gh")
		if err != nil {
			checks = append(checks, Check{Status: Warn, Name: "GitHub CLI", Detail: "gh not found; Git Credential Manager can still authenticate HTTPS"})
		} else if _, outputErr := probe.Output(ctx, ghPath, "auth", "status", "--hostname", cfg.GitHub.Host); outputErr != nil {
			checks = append(checks, Check{Status: Warn, Name: "GitHub CLI", Detail: "gh is installed but does not report an authenticated session"})
		} else {
			checks = append(checks, Check{Status: Pass, Name: "GitHub CLI", Detail: "authenticated session reported"})
		}
	}

	if cfg.Workspace.Root == "" {
		checks = append(checks, Check{Status: Pass, Name: "workspace", Detail: "current directory"})
	} else if root, err := fsutil.ExpandUser(cfg.Workspace.Root); err != nil {
		checks = append(checks, Check{Status: Fail, Name: "workspace", Detail: err.Error()})
	} else if info, statErr := os.Stat(root); statErr == nil && info.IsDir() {
		checks = append(checks, Check{Status: Pass, Name: "workspace", Detail: root})
	} else if os.IsNotExist(statErr) {
		checks = append(checks, Check{Status: Warn, Name: "workspace", Detail: fmt.Sprintf("%s will be created on first clone", root)})
	} else {
		checks = append(checks, Check{Status: Fail, Name: "workspace", Detail: fmt.Sprintf("%s is not a usable directory", root)})
	}
	return checks
}

func Healthy(checks []Check) bool {
	for _, check := range checks {
		if check.Status == Fail {
			return false
		}
	}
	return true
}
