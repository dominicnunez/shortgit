package gitexec

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"strings"

	"github.com/dominicnunez/shortgit/internal/sanitize"
)

type Runner interface {
	Run(ctx context.Context, args ...string) error
	Output(ctx context.Context, args ...string) ([]byte, error)
}

type CommandRunner struct {
	In  io.Reader
	Out io.Writer
	Err io.Writer
	Dir string
}

func NewCommandRunner(in io.Reader, out, errOut io.Writer) *CommandRunner {
	return &CommandRunner{In: in, Out: out, Err: errOut}
}

func (r *CommandRunner) Run(ctx context.Context, args ...string) error {
	command, err := r.command(ctx, args...)
	if err != nil {
		return err
	}
	command.Stdin = r.In
	command.Stdout = r.Out
	command.Stderr = r.Err
	if err := command.Run(); err != nil {
		return fmt.Errorf("git command failed: %w", err)
	}
	return nil
}

func (r *CommandRunner) Output(ctx context.Context, args ...string) ([]byte, error) {
	command, err := r.command(ctx, args...)
	if err != nil {
		return nil, err
	}
	output, err := command.CombinedOutput()
	if err != nil {
		detail := strings.TrimSpace(sanitize.Text(string(output)))
		if detail == "" {
			return nil, fmt.Errorf("git command failed: %w", err)
		}
		return nil, fmt.Errorf("git command failed: %s", detail)
	}
	return output, nil
}

func (r *CommandRunner) command(ctx context.Context, args ...string) (*exec.Cmd, error) {
	gitPath, err := exec.LookPath("git")
	if err != nil {
		return nil, fmt.Errorf("find real git executable: %w", err)
	}
	command := exec.CommandContext(ctx, gitPath, args...)
	command.Dir = r.Dir
	return command, nil
}
