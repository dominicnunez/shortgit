package cli

import (
	"errors"
	"fmt"
	"strings"

	cloneapp "github.com/dominicnunez/shortgit/internal/clone"
	"github.com/dominicnunez/shortgit/internal/config"
	"github.com/dominicnunez/shortgit/internal/trust"
)

var errHelp = errors.New("help requested")

func parseCloneArgs(args []string) (cloneapp.Options, error) {
	opts := cloneapp.Options{HookOverride: trust.Automatic}
	for index := 0; index < len(args); index++ {
		arg := args[index]
		if arg == "--" {
			opts.GitArgs = append(opts.GitArgs, args[index+1:]...)
			break
		}
		if arg == "-h" || arg == "--help" {
			return cloneapp.Options{}, errHelp
		}
		key, inlineValue, hasInline := strings.Cut(arg, "=")
		nextValue := func() (string, error) {
			if hasInline {
				if inlineValue == "" {
					return "", fmt.Errorf("%s needs a value", key)
				}
				return inlineValue, nil
			}
			if index+1 >= len(args) {
				return "", fmt.Errorf("%s needs a value", key)
			}
			index++
			return args[index], nil
		}
		noValue := func() error {
			if hasInline {
				return fmt.Errorf("%s does not take a value", key)
			}
			return nil
		}
		switch key {
		case "--owner":
			value, err := nextValue()
			if err != nil {
				return cloneapp.Options{}, err
			}
			opts.Owner = value
		case "--host":
			value, err := nextValue()
			if err != nil {
				return cloneapp.Options{}, err
			}
			opts.Host = value
		case "--dir":
			value, err := nextValue()
			if err != nil {
				return cloneapp.Options{}, err
			}
			opts.Destination = value
		case "--ssh":
			if err := noValue(); err != nil {
				return cloneapp.Options{}, err
			}
			if opts.Protocol == config.ProtocolHTTPS {
				return cloneapp.Options{}, fmt.Errorf("--ssh and --https cannot be combined")
			}
			opts.Protocol = config.ProtocolSSH
		case "--https":
			if err := noValue(); err != nil {
				return cloneapp.Options{}, err
			}
			if opts.Protocol == config.ProtocolSSH {
				return cloneapp.Options{}, fmt.Errorf("--ssh and --https cannot be combined")
			}
			opts.Protocol = config.ProtocolHTTPS
		case "--hooks":
			if err := noValue(); err != nil {
				return cloneapp.Options{}, err
			}
			if opts.HookOverride == trust.ForceDisable {
				return cloneapp.Options{}, fmt.Errorf("--hooks and --no-hooks cannot be combined")
			}
			opts.HookOverride = trust.ForceEnable
		case "--no-hooks":
			if err := noValue(); err != nil {
				return cloneapp.Options{}, err
			}
			if opts.HookOverride == trust.ForceEnable {
				return cloneapp.Options{}, fmt.Errorf("--hooks and --no-hooks cannot be combined")
			}
			opts.HookOverride = trust.ForceDisable
		case "--no-bootstrap":
			if err := noValue(); err != nil {
				return cloneapp.Options{}, err
			}
			opts.NoBootstrap = true
		case "--dry-run":
			if err := noValue(); err != nil {
				return cloneapp.Options{}, err
			}
			opts.DryRun = true
		default:
			if strings.HasPrefix(arg, "-") {
				return cloneapp.Options{}, fmt.Errorf("unknown dg flag %q; pass git clone flags after --", arg)
			}
			if opts.Input != "" {
				return cloneapp.Options{}, fmt.Errorf("unexpected argument %q; pass git clone flags after --", arg)
			}
			opts.Input = arg
		}
	}
	if opts.Input == "" {
		return cloneapp.Options{}, fmt.Errorf("repository is required")
	}
	return opts, nil
}
