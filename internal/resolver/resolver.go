package resolver

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/dominicnunez/shortgit/internal/config"
)

var (
	scpRemotePattern = regexp.MustCompile(`^([^@\s]+)@([^:\s]+):(.+)$`)
	safeSegment      = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
)

type Repository struct {
	Input       string
	Host        string
	Owner       string
	Name        string
	Protocol    config.Protocol
	ExplicitURL string
}

type Options struct {
	Host          string
	Owner         string
	OwnerOverride bool
	Protocol      config.Protocol
}

func Resolve(input string, opts Options) (Repository, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return Repository{}, fmt.Errorf("repository must not be empty")
	}
	if strings.ContainsAny(input, "\r\n\x00") {
		return Repository{}, fmt.Errorf("repository contains invalid characters")
	}

	if repo, explicit, err := parseExplicit(input, opts.Protocol); explicit || err != nil {
		if err != nil {
			return Repository{}, err
		}
		if opts.OwnerOverride {
			return Repository{}, fmt.Errorf("--owner cannot be used with an explicit repository URL")
		}
		return repo, nil
	}

	host := opts.Host
	if host == "" {
		host = "github.com"
	}
	if err := validateSegment("host", host); err != nil {
		return Repository{}, err
	}
	if opts.Protocol != config.ProtocolSSH && opts.Protocol != config.ProtocolHTTPS {
		return Repository{}, fmt.Errorf("protocol must be %q or %q", config.ProtocolSSH, config.ProtocolHTTPS)
	}

	shorthand := strings.TrimSuffix(input, ".git")
	parts := strings.Split(shorthand, "/")
	var owner, name string
	switch len(parts) {
	case 1:
		owner = opts.Owner
		name = parts[0]
		if owner == "" {
			return Repository{}, fmt.Errorf("repository %q needs github.default_owner or --owner", input)
		}
	case 2:
		if opts.OwnerOverride {
			return Repository{}, fmt.Errorf("--owner only applies to an unqualified repository name")
		}
		owner, name = parts[0], parts[1]
	default:
		return Repository{}, fmt.Errorf("repository shorthand must be <repo> or <owner>/<repo>")
	}
	if err := validateSegment("owner", owner); err != nil {
		return Repository{}, err
	}
	if err := validateSegment("repository name", name); err != nil {
		return Repository{}, err
	}

	return Repository{
		Input:    input,
		Host:     host,
		Owner:    owner,
		Name:     name,
		Protocol: opts.Protocol,
	}, nil
}

func (r Repository) Remote() string {
	if r.ExplicitURL != "" {
		return r.ExplicitURL
	}
	if r.Protocol == config.ProtocolHTTPS {
		return fmt.Sprintf("https://%s/%s/%s.git", r.Host, r.Owner, r.Name)
	}
	return fmt.Sprintf("git@%s:%s/%s.git", r.Host, r.Owner, r.Name)
}

func (r Repository) Label() string {
	if r.Owner != "" && r.Name != "" {
		return r.Owner + "/" + r.Name
	}
	if r.Name != "" {
		return r.Name
	}
	return r.Input
}

// SafeForAutomaticHooks reports whether the remote transport authenticates the
// repository source strongly enough for an automatic tracked-hook decision.
// An explicit --hooks remains available for other transports.
func (r Repository) SafeForAutomaticHooks() bool {
	if r.ExplicitURL == "" {
		return r.Protocol == config.ProtocolSSH || r.Protocol == config.ProtocolHTTPS
	}
	if scpRemotePattern.MatchString(r.ExplicitURL) {
		return true
	}
	parsed, err := url.Parse(r.ExplicitURL)
	if err != nil {
		return false
	}
	return strings.EqualFold(parsed.Scheme, "https") || strings.EqualFold(parsed.Scheme, "ssh")
}

func parseExplicit(input string, protocol config.Protocol) (Repository, bool, error) {
	if strings.Contains(input, "://") {
		parsed, err := url.Parse(input)
		if err != nil || parsed.Scheme == "" {
			return Repository{}, true, fmt.Errorf("invalid repository URL %q", input)
		}
		repo := Repository{Input: input, Host: parsed.Hostname(), Protocol: protocol, ExplicitURL: input}
		repo.Owner, repo.Name = ownerAndName(parsed.Path)
		return repo, true, nil
	}
	match := scpRemotePattern.FindStringSubmatch(input)
	if match == nil {
		return Repository{}, false, nil
	}
	repo := Repository{Input: input, Host: match[2], Protocol: protocol, ExplicitURL: input}
	repo.Owner, repo.Name = ownerAndName(match[3])
	return repo, true, nil
}

func ownerAndName(path string) (string, string) {
	path = strings.Trim(strings.ReplaceAll(path, `\`, "/"), "/")
	parts := strings.Split(path, "/")
	if len(parts) != 2 {
		if len(parts) == 0 {
			return "", ""
		}
		return "", strings.TrimSuffix(parts[len(parts)-1], ".git")
	}
	return parts[0], strings.TrimSuffix(parts[1], ".git")
}

func validateSegment(name, value string) error {
	if value == "" || value == "." || value == ".." {
		return fmt.Errorf("%s is invalid", name)
	}
	if !safeSegment.MatchString(value) {
		return fmt.Errorf("%s contains invalid characters", name)
	}
	return nil
}
