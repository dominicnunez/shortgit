package doctor

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/dominicnunez/shortgit/internal/config"
)

type fakeProbe struct {
	paths   map[string]string
	outputs map[string][]byte
	errors  map[string]error
}

func (p fakeProbe) LookPath(file string) (string, error) {
	if path := p.paths[file]; path != "" {
		return path, nil
	}
	return "", errors.New("not found")
}

func (p fakeProbe) Output(_ context.Context, name string, args ...string) ([]byte, error) {
	key := strings.Join(append([]string{name}, args...), "\x00")
	return p.outputs[key], p.errors[key]
}

func TestRunHealthySSHConfiguration(t *testing.T) {
	t.Parallel()
	cfg := config.Default()
	cfg.GitHub.DefaultOwner = "dominicnunez"
	probe := fakeProbe{
		paths: map[string]string{"git": "/bin/git", "ssh": "/bin/ssh"},
		outputs: map[string][]byte{
			"/bin/git\x00--version":        []byte("git version 2.50.0\n"),
			"/bin/ssh\x00-G\x00github.com": []byte("host github.com\n"),
		},
		errors: map[string]error{},
	}
	checks := Run(context.Background(), cfg, "/config.json", probe)
	if !Healthy(checks) {
		t.Fatalf("checks = %#v", checks)
	}
}

func TestRunFailsWithoutGit(t *testing.T) {
	t.Parallel()
	cfg := config.Default()
	checks := Run(context.Background(), cfg, "/config.json", fakeProbe{paths: map[string]string{}, outputs: map[string][]byte{}, errors: map[string]error{}})
	if Healthy(checks) {
		t.Fatalf("checks unexpectedly healthy: %#v", checks)
	}
	var foundGitFailure, foundOwnerWarning bool
	for _, check := range checks {
		foundGitFailure = foundGitFailure || (check.Name == "git" && check.Status == Fail)
		foundOwnerWarning = foundOwnerWarning || (check.Name == "default owner" && check.Status == Warn)
	}
	if !foundGitFailure || !foundOwnerWarning {
		t.Fatalf("checks = %#v", checks)
	}
}
