package bootstrap

import (
	"os"
	"path/filepath"

	"github.com/dominicnunez/shortgit/internal/project"
)

type Inspection struct {
	ProjectType  string
	HooksPresent bool
}

func Inspect(repoRoot, hooksPath string) (Inspection, error) {
	if _, err := os.Stat(repoRoot); err != nil {
		return Inspection{}, err
	}
	hookDir := hooksPath
	if !filepath.IsAbs(hookDir) {
		hookDir = filepath.Join(repoRoot, hookDir)
	}
	info, err := os.Stat(hookDir)
	hooksPresent := err == nil && info.IsDir()
	if err != nil && !os.IsNotExist(err) {
		return Inspection{}, err
	}
	return Inspection{ProjectType: project.Detect(repoRoot), HooksPresent: hooksPresent}, nil
}
