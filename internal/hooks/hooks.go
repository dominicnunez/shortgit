package hooks

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dominicnunez/shortgit/internal/gitexec"
)

type HookFile struct {
	Name       string
	Tracked    bool
	Executable bool
}

type Status struct {
	RepoRoot   string
	Configured bool
	Path       string
	Exists     bool
	Files      []HookFile
}

func Enable(ctx context.Context, git gitexec.Runner, path string) error {
	if _, err := repoRoot(ctx, git); err != nil {
		return err
	}
	return git.Run(ctx, "config", "--local", "core.hooksPath", path)
}

func Disable(ctx context.Context, git gitexec.Runner) error {
	if _, err := repoRoot(ctx, git); err != nil {
		return err
	}
	if _, err := git.Output(ctx, "config", "--local", "--get", "core.hooksPath"); err != nil {
		return nil
	}
	return git.Run(ctx, "config", "--local", "--unset-all", "core.hooksPath")
}

func Inspect(ctx context.Context, git gitexec.Runner, defaultPath string) (Status, error) {
	root, err := repoRoot(ctx, git)
	if err != nil {
		return Status{}, err
	}
	status := Status{RepoRoot: root, Path: defaultPath}
	if output, err := git.Output(ctx, "config", "--local", "--get", "core.hooksPath"); err == nil {
		if configuredPath := strings.TrimSpace(string(output)); configuredPath != "" {
			status.Configured = true
			status.Path = configuredPath
		}
	}
	hooksDir := status.Path
	if !filepath.IsAbs(hooksDir) {
		hooksDir = filepath.Join(root, hooksDir)
	}
	entries, err := os.ReadDir(hooksDir)
	if os.IsNotExist(err) {
		return status, nil
	}
	if err != nil {
		return Status{}, fmt.Errorf("read hooks directory: %w", err)
	}
	status.Exists = true

	tracked, executable := trackedHooks(ctx, git, status.Path)
	for _, entry := range entries {
		if entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		info, infoErr := entry.Info()
		isExecutable := executable[entry.Name()]
		if infoErr == nil && info.Mode().Perm()&0o111 != 0 {
			isExecutable = true
		}
		status.Files = append(status.Files, HookFile{
			Name:       entry.Name(),
			Tracked:    tracked[entry.Name()],
			Executable: isExecutable,
		})
	}
	return status, nil
}

func repoRoot(ctx context.Context, git gitexec.Runner) (string, error) {
	output, err := git.Output(ctx, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", fmt.Errorf("current directory is not a Git repository: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

func trackedHooks(ctx context.Context, git gitexec.Runner, hooksPath string) (map[string]bool, map[string]bool) {
	tracked := make(map[string]bool)
	executable := make(map[string]bool)
	pathspec := filepath.ToSlash(filepath.Join(hooksPath, "*"))
	output, err := git.Output(ctx, "ls-files", "--stage", "--", pathspec)
	if err != nil {
		return tracked, executable
	}
	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) != 2 {
			continue
		}
		fields := strings.Fields(parts[0])
		if len(fields) == 0 {
			continue
		}
		name := filepath.Base(filepath.FromSlash(parts[1]))
		tracked[name] = true
		executable[name] = fields[0] == "100755"
	}
	return tracked, executable
}
