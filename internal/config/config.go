package config

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var safeConfigAtom = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

type Protocol string

const (
	ProtocolSSH   Protocol = "ssh"
	ProtocolHTTPS Protocol = "https"
)

type Config struct {
	GitHub    GitHubConfig    `json:"github"`
	Workspace WorkspaceConfig `json:"workspace"`
	Hooks     HooksConfig     `json:"hooks"`
	Bootstrap BootstrapConfig `json:"bootstrap"`
}

type GitHubConfig struct {
	Host         string   `json:"host"`
	DefaultOwner string   `json:"default_owner"`
	Protocol     Protocol `json:"protocol"`
}

type WorkspaceConfig struct {
	Root                   string `json:"root"`
	UseOwnerSubdirectories bool   `json:"use_owner_subdirectories"`
}

type HooksConfig struct {
	Path                  string   `json:"path"`
	EnableForDefaultOwner bool     `json:"enable_for_default_owner"`
	TrustedOwners         []string `json:"trusted_owners"`
}

type BootstrapConfig struct {
	Enabled                      bool `json:"enabled"`
	GoModDownloadForTrustedRepos bool `json:"go_mod_download_for_trusted_repos"`
}

func Default() Config {
	return Config{
		GitHub: GitHubConfig{
			Host:     "github.com",
			Protocol: ProtocolSSH,
		},
		Hooks: HooksConfig{
			Path:                  ".githooks",
			EnableForDefaultOwner: true,
			TrustedOwners:         []string{},
		},
		Bootstrap: BootstrapConfig{Enabled: true},
	}
}

func (c Config) Validate() error {
	if err := validateAtom("github.host", c.GitHub.Host, false); err != nil {
		return err
	}
	if c.GitHub.DefaultOwner != "" {
		if err := validateAtom("github.default_owner", c.GitHub.DefaultOwner, false); err != nil {
			return err
		}
	}
	if c.GitHub.Protocol != ProtocolSSH && c.GitHub.Protocol != ProtocolHTTPS {
		return fmt.Errorf("github.protocol must be %q or %q", ProtocolSSH, ProtocolHTTPS)
	}
	if c.Hooks.Path == "" {
		return fmt.Errorf("hooks.path must not be empty")
	}
	if filepath.IsAbs(c.Hooks.Path) {
		return fmt.Errorf("hooks.path must be relative to the repository")
	}
	cleanHooks := filepath.Clean(c.Hooks.Path)
	if cleanHooks == "." || cleanHooks == ".." || strings.HasPrefix(cleanHooks, ".."+string(filepath.Separator)) {
		return fmt.Errorf("hooks.path must stay inside the repository")
	}
	if strings.ContainsAny(c.Hooks.Path, "\r\n\x00") {
		return fmt.Errorf("hooks.path contains invalid characters")
	}
	for _, owner := range c.Hooks.TrustedOwners {
		if err := validateAtom("hooks.trusted_owners", owner, false); err != nil {
			return err
		}
	}
	if c.Bootstrap.GoModDownloadForTrustedRepos {
		return fmt.Errorf("bootstrap.go_mod_download_for_trusted_repos is reserved for a future release and must remain false")
	}
	return nil
}

func (c *Config) Set(key, value string) error {
	switch key {
	case "github.host":
		c.GitHub.Host = strings.TrimSpace(value)
	case "github.default_owner":
		c.GitHub.DefaultOwner = strings.TrimSpace(value)
	case "github.protocol":
		c.GitHub.Protocol = Protocol(strings.ToLower(strings.TrimSpace(value)))
	case "workspace.root":
		c.Workspace.Root = strings.TrimSpace(value)
	case "workspace.use_owner_subdirectories":
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			return fmt.Errorf("%s expects true or false", key)
		}
		c.Workspace.UseOwnerSubdirectories = parsed
	case "hooks.path":
		c.Hooks.Path = strings.TrimSpace(value)
	case "hooks.enable_for_default_owner":
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			return fmt.Errorf("%s expects true or false", key)
		}
		c.Hooks.EnableForDefaultOwner = parsed
	case "hooks.trusted_owners":
		c.Hooks.TrustedOwners = splitOwners(value)
	case "bootstrap.enabled":
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			return fmt.Errorf("%s expects true or false", key)
		}
		c.Bootstrap.Enabled = parsed
	default:
		return fmt.Errorf("unsupported config key %q", key)
	}
	return c.Validate()
}

func validateAtom(name, value string, allowEmpty bool) error {
	if value == "" {
		if allowEmpty {
			return nil
		}
		return fmt.Errorf("%s must not be empty", name)
	}
	if !safeConfigAtom.MatchString(value) || value == "." || value == ".." {
		return fmt.Errorf("%s contains invalid characters", name)
	}
	return nil
}

func splitOwners(value string) []string {
	seen := make(map[string]struct{})
	owners := make([]string, 0)
	for _, raw := range strings.Split(value, ",") {
		owner := strings.TrimSpace(raw)
		if owner == "" {
			continue
		}
		key := strings.ToLower(owner)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		owners = append(owners, owner)
	}
	return owners
}
