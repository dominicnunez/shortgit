package bootstrap

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInspect(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/test\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, ".githooks"), 0o755); err != nil {
		t.Fatal(err)
	}
	inspection, err := Inspect(root, ".githooks")
	if err != nil {
		t.Fatal(err)
	}
	if inspection.ProjectType != "Go" || !inspection.HooksPresent {
		t.Fatalf("inspection = %#v", inspection)
	}
}
