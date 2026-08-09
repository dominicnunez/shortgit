package project

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetect(t *testing.T) {
	t.Parallel()
	tests := []struct {
		marker string
		want   string
	}{
		{"go.mod", "Go"},
		{"Cargo.toml", "Rust"},
		{"package.json", "Node.js"},
		{"pyproject.toml", "Python"},
		{"app.csproj", ".NET"},
	}
	for _, test := range tests {
		test := test
		t.Run(test.marker, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			if err := os.WriteFile(filepath.Join(root, test.marker), []byte("test"), 0o600); err != nil {
				t.Fatal(err)
			}
			if got := Detect(root); got != test.want {
				t.Fatalf("Detect() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestDetectUnknown(t *testing.T) {
	t.Parallel()
	if got := Detect(t.TempDir()); got != "unknown" {
		t.Fatalf("Detect() = %q, want unknown", got)
	}
}
