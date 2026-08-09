package cli

import (
	"bytes"
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/dominicnunez/shortgit/internal/config"
)

type memoryStore struct{ cfg config.Config }

func (s *memoryStore) Load(context.Context) (config.Config, error) { return s.cfg, nil }
func (s *memoryStore) Save(_ context.Context, cfg config.Config) error {
	s.cfg = cfg
	return nil
}

type fakeGit struct {
	runs [][]string
}

func (f *fakeGit) Run(_ context.Context, args ...string) error {
	f.runs = append(f.runs, append([]string(nil), args...))
	return nil
}
func (f *fakeGit) Output(context.Context, ...string) ([]byte, error) { return nil, nil }

func TestCloneDryRunDoesNotExecuteGit(t *testing.T) {
	t.Parallel()
	cfg := config.Default()
	cfg.GitHub.DefaultOwner = "dominicnunez"
	store := &memoryStore{cfg: cfg}
	git := &fakeGit{}
	var out, errOut bytes.Buffer
	app := App{Out: &out, Err: &errOut, Store: store, Git: git, Getwd: func() (string, error) { return "/work", nil }}
	exit := app.Run(context.Background(), []string{"clone", "archguard", "--dry-run", "--", "--depth", "1"})
	if exit != 0 {
		t.Fatalf("exit = %d, stderr = %s", exit, errOut.String())
	}
	if len(git.runs) != 0 {
		t.Fatalf("dry run executed git: %#v", git.runs)
	}
	if !strings.Contains(out.String(), "git clone -c core.hooksPath=.githooks --depth 1 -- git@github.com:dominicnunez/archguard.git") {
		t.Fatalf("unexpected dry-run output: %s", out.String())
	}
}

func TestClonePassthroughPreservesArgumentArray(t *testing.T) {
	t.Parallel()
	cfg := config.Default()
	cfg.GitHub.DefaultOwner = "dominicnunez"
	git := &fakeGit{}
	var out, errOut bytes.Buffer
	app := App{Out: &out, Err: &errOut, Store: &memoryStore{cfg: cfg}, Git: git, Getwd: func() (string, error) { return "/work", nil }}
	exit := app.Run(context.Background(), []string{"clone", "openai/openai-go", "--no-bootstrap", "--", "--depth", "1", "--branch", "main"})
	if exit != 0 {
		t.Fatalf("exit = %d, stderr = %s", exit, errOut.String())
	}
	want := [][]string{{"clone", "--depth", "1", "--branch", "main", "--", "git@github.com:openai/openai-go.git"}}
	if !reflect.DeepEqual(git.runs, want) {
		t.Fatalf("git runs = %#v, want %#v", git.runs, want)
	}
}

func TestCloneRejectsUnknownWrapperFlag(t *testing.T) {
	t.Parallel()
	cfg := config.Default()
	cfg.GitHub.DefaultOwner = "dominicnunez"
	var out, errOut bytes.Buffer
	app := App{Out: &out, Err: &errOut, Store: &memoryStore{cfg: cfg}, Git: &fakeGit{}, Getwd: func() (string, error) { return "/work", nil }}
	if exit := app.Run(context.Background(), []string{"clone", "archguard", "--depth", "1"}); exit == 0 {
		t.Fatal("unknown wrapper flag unexpectedly succeeded")
	}
	if !strings.Contains(errOut.String(), "after --") {
		t.Fatalf("stderr = %q", errOut.String())
	}
}

func TestCloneRejectsBooleanFlagValue(t *testing.T) {
	t.Parallel()
	cfg := config.Default()
	cfg.GitHub.DefaultOwner = "dominicnunez"
	var out, errOut bytes.Buffer
	app := App{Out: &out, Err: &errOut, Store: &memoryStore{cfg: cfg}, Git: &fakeGit{}, Getwd: func() (string, error) { return "/work", nil }}
	if exit := app.Run(context.Background(), []string{"clone", "archguard", "--hooks=false"}); exit == 0 {
		t.Fatal("boolean flag value unexpectedly succeeded")
	}
	if !strings.Contains(errOut.String(), "does not take a value") {
		t.Fatalf("stderr = %q", errOut.String())
	}
}
