package hooks

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type fakeGit struct {
	outputs map[string][]byte
	errors  map[string]error
	runs    [][]string
}

func (f *fakeGit) Run(_ context.Context, args ...string) error {
	f.runs = append(f.runs, append([]string(nil), args...))
	return f.errors[key(args)]
}

func (f *fakeGit) Output(_ context.Context, args ...string) ([]byte, error) {
	return f.outputs[key(args)], f.errors[key(args)]
}

func key(args []string) string { return strings.Join(args, "\x00") }

func TestInspectTrackedExecutableHook(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	hookDir := filepath.Join(root, ".githooks")
	if err := os.Mkdir(hookDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hookDir, "pre-commit"), []byte("#!/bin/sh\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git := &fakeGit{outputs: map[string][]byte{
		key([]string{"rev-parse", "--show-toplevel"}):                 []byte(root + "\n"),
		key([]string{"config", "--local", "--get", "core.hooksPath"}): []byte(".githooks\n"),
		key([]string{"ls-files", "--stage", "--", ".githooks/*"}):     []byte("100755 abcdef 0\t.githooks/pre-commit\n"),
	}, errors: map[string]error{}}

	status, err := Inspect(context.Background(), git, ".githooks")
	if err != nil {
		t.Fatal(err)
	}
	if !status.Configured || !status.Exists || len(status.Files) != 1 {
		t.Fatalf("status = %#v", status)
	}
	if !status.Files[0].Tracked || !status.Files[0].Executable {
		t.Fatalf("hook = %#v", status.Files[0])
	}
}

func TestEnableAndDisableUseRepositoryLocalConfig(t *testing.T) {
	t.Parallel()
	rootKey := key([]string{"rev-parse", "--show-toplevel"})
	getKey := key([]string{"config", "--local", "--get", "core.hooksPath"})
	git := &fakeGit{outputs: map[string][]byte{rootKey: []byte("/repo\n"), getKey: []byte(".githooks\n")}, errors: map[string]error{}}
	if err := Enable(context.Background(), git, ".githooks"); err != nil {
		t.Fatal(err)
	}
	if err := Disable(context.Background(), git); err != nil {
		t.Fatal(err)
	}
	want := [][]string{
		{"config", "--local", "core.hooksPath", ".githooks"},
		{"config", "--local", "--unset-all", "core.hooksPath"},
	}
	if !reflect.DeepEqual(git.runs, want) {
		t.Fatalf("runs = %#v, want %#v", git.runs, want)
	}
}

func TestDisableIsIdempotentWhenUnset(t *testing.T) {
	t.Parallel()
	rootKey := key([]string{"rev-parse", "--show-toplevel"})
	getKey := key([]string{"config", "--local", "--get", "core.hooksPath"})
	git := &fakeGit{
		outputs: map[string][]byte{rootKey: []byte("/repo\n")},
		errors:  map[string]error{getKey: errors.New("not set")},
	}
	if err := Disable(context.Background(), git); err != nil {
		t.Fatal(err)
	}
	if len(git.runs) != 0 {
		t.Fatalf("unexpected git mutation: %#v", git.runs)
	}
}
