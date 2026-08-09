package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/dominicnunez/shortgit/internal/cli"
	"github.com/dominicnunez/shortgit/internal/config"
	"github.com/dominicnunez/shortgit/internal/doctor"
	"github.com/dominicnunez/shortgit/internal/gitexec"
)

var version = "dev"

func main() {
	configPath, err := config.DefaultPath()
	if err != nil {
		fmt.Fprintf(os.Stderr, "dg: determine config path: %v\n", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	app := cli.App{
		Out:        os.Stdout,
		Err:        os.Stderr,
		Store:      config.FileStore{Path: configPath},
		ConfigPath: configPath,
		Git:        gitexec.NewCommandRunner(os.Stdin, os.Stdout, os.Stderr),
		Probe:      doctor.OSProbe{},
		Getwd:      os.Getwd,
		Version:    version,
	}
	os.Exit(app.Run(ctx, os.Args[1:]))
}
