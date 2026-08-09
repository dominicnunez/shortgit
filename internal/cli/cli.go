package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	cloneapp "github.com/dominicnunez/shortgit/internal/clone"
	"github.com/dominicnunez/shortgit/internal/config"
	"github.com/dominicnunez/shortgit/internal/doctor"
	"github.com/dominicnunez/shortgit/internal/gitexec"
	"github.com/dominicnunez/shortgit/internal/hooks"
	repostatus "github.com/dominicnunez/shortgit/internal/repo"
	"github.com/dominicnunez/shortgit/internal/sanitize"
)

type App struct {
	Out        io.Writer
	Err        io.Writer
	Store      config.Store
	ConfigPath string
	Git        gitexec.Runner
	Probe      doctor.Probe
	Getwd      func() (string, error)
	Version    string
}

func (a App) Run(ctx context.Context, args []string) int {
	if len(args) == 0 {
		a.printHelp()
		return 0
	}
	var err error
	switch args[0] {
	case "help", "-h", "--help":
		a.printHelp()
		return 0
	case "version", "--version":
		fmt.Fprintf(a.Out, "dg %s\n", a.Version)
		return 0
	case "clone":
		err = a.runClone(ctx, args[1:])
	case "config":
		err = a.runConfig(ctx, args[1:])
	case "doctor":
		err = a.runDoctor(ctx, args[1:])
	case "hooks":
		err = a.runHooks(ctx, args[1:])
	case "repo":
		err = a.runRepo(ctx, args[1:])
	default:
		err = fmt.Errorf("unknown command %q", args[0])
	}
	if errors.Is(err, errHelp) {
		return 0
	}
	if err != nil {
		fmt.Fprintf(a.Err, "dg: %s\n", sanitize.Text(err.Error()))
		return 1
	}
	return 0
}

func (a App) runClone(ctx context.Context, args []string) error {
	opts, err := parseCloneArgs(args)
	if errors.Is(err, errHelp) {
		a.printCloneHelp()
		return errHelp
	}
	if err != nil {
		return err
	}
	cfg, err := a.Store.Load(ctx)
	if err != nil {
		return err
	}
	cwd, err := a.Getwd()
	if err != nil {
		return fmt.Errorf("get current directory: %w", err)
	}
	plan, err := cloneapp.BuildPlan(cfg, cwd, opts)
	if err != nil {
		return err
	}
	if opts.DryRun {
		fmt.Fprintf(a.Out, "%s\n", renderCommand("git", plan.GitArgs))
		fmt.Fprintf(a.Out, "hooks: %s (%s)\n", enabled(plan.Hooks.EnableHooks), plan.Hooks.Reason)
		fmt.Fprintf(a.Out, "destination: %s\n", plan.ClonePath)
		fmt.Fprintf(a.Out, "bootstrap inspection: %s\n", enabled(plan.Bootstrap))
		return nil
	}
	result, err := (cloneapp.Service{Git: a.Git}).Execute(ctx, cfg, plan, false)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.Out, "cloned %s to %s\n", plan.Repository.Label(), plan.ClonePath)
	fmt.Fprintf(a.Out, "hooks: %s (%s)\n", enabled(plan.Hooks.EnableHooks), plan.Hooks.Reason)
	if result.Inspection != nil {
		fmt.Fprintf(a.Out, "project: %s\n", result.Inspection.ProjectType)
		if plan.Hooks.EnableHooks && !result.Inspection.HooksPresent {
			fmt.Fprintf(a.Out, "hooks directory: not present at %s\n", cfg.Hooks.Path)
		}
	}
	return nil
}

func (a App) runConfig(ctx context.Context, args []string) error {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		a.printConfigHelp()
		return nil
	}
	switch args[0] {
	case "show":
		if len(args) != 1 {
			return fmt.Errorf("usage: dg config show")
		}
		cfg, err := a.Store.Load(ctx)
		if err != nil {
			return err
		}
		data, err := json.MarshalIndent(cfg, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintf(a.Out, "%s\n", data)
		fmt.Fprintf(a.Out, "config file: %s\n", a.ConfigPath)
		return nil
	case "set":
		if len(args) != 3 {
			return fmt.Errorf("usage: dg config set <key> <value>")
		}
		cfg, err := a.Store.Load(ctx)
		if err != nil {
			return err
		}
		if err := cfg.Set(args[1], args[2]); err != nil {
			return err
		}
		if err := a.Store.Save(ctx, cfg); err != nil {
			return err
		}
		fmt.Fprintf(a.Out, "set %s in %s\n", args[1], a.ConfigPath)
		return nil
	default:
		return fmt.Errorf("unknown config action %q", args[0])
	}
}

func (a App) runDoctor(ctx context.Context, args []string) error {
	if len(args) != 0 {
		return fmt.Errorf("usage: dg doctor")
	}
	cfg, loadErr := a.Store.Load(ctx)
	if loadErr != nil {
		cfg = config.Default()
	}
	checks := doctor.Run(ctx, cfg, a.ConfigPath, a.Probe)
	if loadErr != nil {
		checks[0] = doctor.Check{Status: doctor.Fail, Name: "config", Detail: loadErr.Error()}
	}
	for _, check := range checks {
		fmt.Fprintf(a.Out, "%-4s  %-14s %s\n", check.Status, check.Name, check.Detail)
	}
	if !doctor.Healthy(checks) {
		return fmt.Errorf("doctor found blocking problems")
	}
	return nil
}

func (a App) runHooks(ctx context.Context, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: dg hooks <status|enable|disable>")
	}
	cfg, err := a.Store.Load(ctx)
	if err != nil {
		return err
	}
	switch args[0] {
	case "enable":
		if err := hooks.Enable(ctx, a.Git, cfg.Hooks.Path); err != nil {
			return err
		}
		fmt.Fprintf(a.Out, "enabled core.hooksPath=%s\n", cfg.Hooks.Path)
		return nil
	case "disable":
		if err := hooks.Disable(ctx, a.Git); err != nil {
			return err
		}
		fmt.Fprintln(a.Out, "disabled repository-local core.hooksPath")
		return nil
	case "status":
		status, err := hooks.Inspect(ctx, a.Git, cfg.Hooks.Path)
		if err != nil {
			return err
		}
		printHooks(a.Out, status)
		return nil
	default:
		return fmt.Errorf("unknown hooks action %q", args[0])
	}
}

func (a App) runRepo(ctx context.Context, args []string) error {
	if len(args) != 1 || args[0] != "status" {
		return fmt.Errorf("usage: dg repo status")
	}
	cfg, err := a.Store.Load(ctx)
	if err != nil {
		return err
	}
	status, err := repostatus.Inspect(ctx, a.Git, cfg)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.Out, "root: %s\n", status.Root)
	fmt.Fprintf(a.Out, "remote: %s\n", fallback(sanitize.Text(status.Remote), "not configured"))
	fmt.Fprintf(a.Out, "repository: %s\n", fallback(status.OwnerRepo, "unknown"))
	fmt.Fprintf(a.Out, "project: %s\n", status.ProjectType)
	printHooks(a.Out, status.Hooks)
	return nil
}

func printHooks(out io.Writer, status hooks.Status) {
	fmt.Fprintf(out, "hooks configured: %s\n", enabled(status.Configured))
	fmt.Fprintf(out, "hooks path: %s\n", status.Path)
	fmt.Fprintf(out, "hooks directory: %s\n", enabled(status.Exists))
	if len(status.Files) == 0 {
		fmt.Fprintln(out, "tracked hooks: none")
		return
	}
	for _, file := range status.Files {
		fmt.Fprintf(out, "hook %s: tracked=%t executable=%t\n", file.Name, file.Tracked, file.Executable)
	}
}

func (a App) printHelp() {
	fmt.Fprintln(a.Out, `dg is a thin, trust-aware front-end around real Git.

Usage:
  dg clone <repository> [options] [-- <git-clone-args...>]
  dg config <show|set>
  dg doctor
  dg hooks <status|enable|disable>
  dg repo status

Run "dg clone --help" for clone options.`)
}

func (a App) printCloneHelp() {
	fmt.Fprintln(a.Out, `Usage: dg clone <repository> [options] [-- <git-clone-args...>]

Options:
  --owner <owner>   override the configured default owner
  --host <host>     override the configured Git host
  --ssh             use an SSH remote for shorthand input
  --https           use an HTTPS remote for shorthand input
  --hooks           explicitly enable tracked repository hooks
  --no-hooks        disable tracked repository hooks
  --dir <path>      clone to a specific destination
  --no-bootstrap    skip safe post-clone inspection
  --dry-run         print the resolved command without running Git`)
}

func (a App) printConfigHelp() {
	fmt.Fprintln(a.Out, `Usage:
  dg config show
  dg config set <key> <value>

Keys:
  github.host
  github.default_owner
  github.protocol
  workspace.root
  workspace.use_owner_subdirectories
  hooks.path
  hooks.enable_for_default_owner
  hooks.trusted_owners
  bootstrap.enabled`)
}

func renderCommand(command string, args []string) string {
	parts := []string{command}
	for _, arg := range args {
		arg = sanitize.Text(arg)
		if arg != "" && !strings.ContainsAny(arg, " \t\r\n\"") {
			parts = append(parts, arg)
		} else {
			parts = append(parts, strconv.Quote(arg))
		}
	}
	return strings.Join(parts, " ")
}

func enabled(value bool) string {
	if value {
		return "enabled"
	}
	return "disabled"
}

func fallback(value, fallbackValue string) string {
	if value == "" {
		return fallbackValue
	}
	return value
}
