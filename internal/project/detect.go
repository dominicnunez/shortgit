package project

import (
	"os"
	"path/filepath"
)

func Detect(root string) string {
	markers := []struct {
		name string
		file string
	}{
		{"Go", "go.mod"},
		{"Rust", "Cargo.toml"},
		{"Node.js", "package.json"},
		{"Python", "pyproject.toml"},
		{"Python", "requirements.txt"},
		{"Java (Maven)", "pom.xml"},
		{"Java (Gradle)", "build.gradle"},
		{"Java (Gradle)", "build.gradle.kts"},
	}
	for _, marker := range markers {
		if info, err := os.Stat(filepath.Join(root, marker.file)); err == nil && !info.IsDir() {
			return marker.name
		}
	}
	if matches, _ := filepath.Glob(filepath.Join(root, "*.sln")); len(matches) > 0 {
		return ".NET"
	}
	if matches, _ := filepath.Glob(filepath.Join(root, "*.csproj")); len(matches) > 0 {
		return ".NET"
	}
	return "unknown"
}
