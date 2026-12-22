package plan

import (
	"fmt"
	"net/url"
	"path"
	"regexp"
	"sort"
	"strings"

	v2 "github.com/chanzuckerberg/fogg/config/v2"
	"github.com/chanzuckerberg/fogg/plugins"
)

// Mise is the repo-level plan for mise adoption (.config/mise/conf.d/fogg.toml).
type Mise struct {
	Enabled bool `yaml:"enabled"`
	// HasTerraformProviders is true when plugins.terraform_providers is non-empty, `make setup` then still runs `fogg setup`
	HasTerraformProviders bool `yaml:"has_terraform_providers,omitempty"`
	// Platforms are mise platform keys (linux-x64, macos-arm64, ...)
	Platforms []string `yaml:"platforms,omitempty"`
	// Tools are the fogg-owned tools: fogg itself first, then custom_plugins by name
	Tools []MiseTool `yaml:"tools,omitempty"`
	// Warnings are mapping caveats, logged by apply and rendered next to the tool
	Warnings []string `yaml:"warnings,omitempty"`
}

// MiseToolPlatform is the per-platform part of a mise tool entry.
type MiseToolPlatform struct {
	Key          string `yaml:"key"`                     // mise platform key
	AssetPattern string `yaml:"asset_pattern,omitempty"` // github backend
	URL          string `yaml:"url,omitempty"`           // http backend
}

// MiseTool is one `[tools."<backend>"]` entry.
type MiseTool struct {
	Name            string             `yaml:"name"`    // fogg name, also the binary name to verify with `mise which`
	Backend         string             `yaml:"backend"` // github:owner/repo or http:name
	Version         string             `yaml:"version"`
	VersionPrefix   string             `yaml:"version_prefix,omitempty"`
	Bin             string             `yaml:"bin,omitempty"`    // rename a single-file download
	Format          string             `yaml:"format,omitempty"` // http backend archive format
	StripComponents int                `yaml:"strip_components,omitempty"`
	Platforms       []MiseToolPlatform `yaml:"platforms,omitempty"`
	Warnings        []string           `yaml:"warnings,omitempty"`
}

const (
	foggMiseBackend = "github:vincenthsh/fogg"
	foggToolName    = "fogg"
)

var (
	githubReleaseURL = regexp.MustCompile(`^https://github\.com/([^/]+)/([^/]+)/releases/download/([^/]+)/([^/]+)$`)
	semverInURL      = regexp.MustCompile(`\d+\.\d+\.\d+`)
	tagVersion       = regexp.MustCompile(`^([^0-9]*)(\d.*)$`)
)

func (p *Plan) buildMise(c *v2.Config) (Mise, error) {
	if !v2.ResolveMiseEnabled(c) {
		return Mise{}, nil
	}
	platforms, err := v2.ResolveMisePlatforms(c.Defaults.Common)
	if err != nil {
		return Mise{}, fmt.Errorf("mise.enabled: %w", err)
	}
	m := Mise{Enabled: true, HasTerraformProviders: len(c.Plugins.TerraformProviders) > 0}
	for _, pl := range platforms {
		m.Platforms = append(m.Platforms, pl.Key)
	}

	foggTool, warns := foggMiseTool(p.Version, platforms)
	if foggTool != nil {
		m.Tools = append(m.Tools, *foggTool)
	}
	m.Warnings = append(m.Warnings, warns...)

	names := make([]string, 0, len(c.Plugins.CustomPlugins))
	for name := range c.Plugins.CustomPlugins {
		names = append(names, name)
	}
	sort.Strings(names)
	owner := map[string]string{}
	for _, t := range m.Tools {
		owner[t.Backend] = t.Name
	}
	for _, name := range names {
		tool, warns, err := MapCustomPluginToMise(name, c.Plugins.CustomPlugins[name], platforms)
		if err != nil {
			return Mise{}, err
		}
		for _, w := range warns {
			m.Warnings = append(m.Warnings, fmt.Sprintf("%s: %s", name, w))
		}
		if tool != nil {
			// a mise [tools] key can appear only once per file: two custom_plugins
			// from the same GitHub repo would render duplicate TOML tables.
			if other, dup := owner[tool.Backend]; dup {
				return Mise{}, fmt.Errorf("mise.enabled: custom_plugins %q and %q both map to the mise tool %q; mise installs one tool per key, so keep one of them in fogg.yml and install the other via your own mise.toml", other, name, tool.Backend)
			}
			owner[tool.Backend] = name
			tool.Warnings = warns
			m.Tools = append(m.Tools, *tool)
		}
	}
	return m, nil
}

// foggMiseTool maps fogg itself. Release assets only exist for darwin and linux (amd64, arm64).
func foggMiseTool(version string, platforms []v2.MisePlatform) (*MiseTool, []string) {
	if !isReleaseVersion(version) {
		return nil, []string{fmt.Sprintf("fogg: version %q is not a release (dev build), fogg is not pinned in mise, pin it in your mise.toml instead", version)}
	}
	tool := MiseTool{
		Name:    foggToolName,
		Backend: foggMiseBackend,
		Version: version,
	}
	var warns []string
	for _, pl := range platforms {
		if pl.OS != "darwin" && pl.OS != "linux" {
			warns = append(warns, fmt.Sprintf("fogg: no release assets for mise platform %s, skipped", pl.Key))
			continue
		}
		tool.Platforms = append(tool.Platforms, MiseToolPlatform{
			Key:          pl.Key,
			AssetPattern: fmt.Sprintf("fogg_%s_%s_%s.tar.gz", version, pl.OS, pl.Arch),
		})
	}
	tool.Warnings = warns
	return &tool, warns
}

var releaseVersion = regexp.MustCompile(`^v?\d+\.\d+\.\d+$`)

// isReleaseVersion is true for plain x.y.z versions that have a github release,
// false for dev builds such as undefined-pre+undefined.dirty or 1.2.3-pre+abc.dirty.
func isReleaseVersion(v string) bool {
	return releaseVersion.MatchString(v)
}

// MapCustomPluginToMise maps a fogg custom plugin to a mise tool for the given platforms.
// It returns a nil tool (plus a warning explaining why) when the plugin cannot be mapped.
// Warnings flag caveats the user should review; they do not prevent a mapping.
func MapCustomPluginToMise(name string, cp *plugins.CustomPlugin, platforms []v2.MisePlatform) (*MiseTool, []string, error) {
	var warns []string
	if cp == nil {
		return nil, []string{"plugin has no configuration, skipped"}, nil
	}
	if len(platforms) == 0 {
		return nil, []string{"no platforms to map, skipped"}, nil
	}

	urls := make([]string, len(platforms))
	for i, pl := range platforms {
		osName, archName := pl.OS, pl.Arch
		if cp.OsMap != nil {
			if mapped, ok := cp.OsMap[osName]; ok {
				osName = mapped
			} else {
				warns = append(warns, fmt.Sprintf("os %s (mise platform %s) not found in os_map", osName, pl.Key))
			}
		}
		if cp.ArchMap != nil {
			if mapped, ok := cp.ArchMap[archName]; ok {
				archName = mapped
			} else {
				warns = append(warns, fmt.Sprintf("arch %s (mise platform %s) not found in arch_map", archName, pl.Key))
			}
		}
		rendered, err := plugins.Template(cp.URL, osName, archName)
		if err != nil {
			return nil, nil, err
		}
		urls[i] = rendered
	}

	if len(platforms) > 1 && allEqual(urls) {
		warns = append(warns, "url does not vary by platform (no {{.OS}}/{{.Arch}}): the same asset is used for every platform, check it is correct")
	} else {
		if !strings.Contains(cp.URL, ".Arch") && distinct(platforms, func(p v2.MisePlatform) string { return p.Arch }) {
			warns = append(warns, "url does not vary by arch (no {{.Arch}}, or a hardcoded arch): platforms with different architectures get the same arch in the asset name, check it is correct (asset names are also case sensitive)")
		}
		if !strings.Contains(cp.URL, ".OS") && distinct(platforms, func(p v2.MisePlatform) string { return p.OS }) {
			warns = append(warns, "url does not vary by os (no {{.OS}}, or a hardcoded os): platforms with different operating systems get the same os in the asset name, check it is correct (asset names are also case sensitive)")
		}
	}

	strip := 0
	if cp.TarConfig != nil {
		strip = cp.TarConfig.StripComponents
	}

	tool := &MiseTool{Name: name}
	if owner, repo, tag, assets, ok := parseGithubReleases(urls); ok {
		if version, prefix, ok := splitTag(tag); ok {
			tool.Backend = fmt.Sprintf("github:%s/%s", owner, repo)
			tool.Version = version
			tool.VersionPrefix = prefix
			for i, pl := range platforms {
				tool.Platforms = append(tool.Platforms, MiseToolPlatform{Key: pl.Key, AssetPattern: assets[i]})
			}
			switch cp.Format {
			case plugins.TypePluginFormatBin:
				tool.Bin = name
			case plugins.TypePluginFormatTar, plugins.TypePluginFormatZip:
				if strip > 0 {
					tool.StripComponents = strip
				}
			}
			return tool, warns, nil
		}
		warns = append(warns, fmt.Sprintf("cannot derive a version from github release tag %q, falling back to the http backend", tag))
	} else if hosts := hostsOf(urls); len(hosts) > 1 {
		warns = append(warns, fmt.Sprintf("urls span multiple hosts or repos (%s), using the http backend", strings.Join(hosts, ", ")))
	} else if githubReleaseURL.MatchString(urls[0]) {
		warns = append(warns, "github release tag differs between platforms, using the http backend")
	}

	// http backend
	version := semverInURL.FindString(urls[0])
	if version == "" {
		warns = append(warns, "cannot derive a version from the url (no x.y.z found), tool skipped; pin it in your mise.toml instead")
		return nil, warns, nil
	}
	tool.Backend = "http:" + name
	tool.Version = version
	switch cp.Format {
	case plugins.TypePluginFormatBin:
		tool.Bin = name
	case plugins.TypePluginFormatTar:
		tool.Format = tarFormat(urls[0])
		tool.StripComponents = strip
	case plugins.TypePluginFormatZip:
		tool.Format = "zip"
		tool.StripComponents = strip
	default:
		return nil, append(warns, fmt.Sprintf("unknown plugin format %q, tool skipped", cp.Format)), nil
	}
	for i, pl := range platforms {
		tool.Platforms = append(tool.Platforms, MiseToolPlatform{Key: pl.Key, URL: urls[i]})
	}
	return tool, warns, nil
}

func allEqual(s []string) bool {
	for _, v := range s {
		if v != s[0] {
			return false
		}
	}
	return true
}

// parseGithubReleases returns owner, repo, tag and asset names when every url is a
// github release download from the same owner/repo/tag.
func parseGithubReleases(urls []string) (owner, repo, tag string, assets []string, ok bool) {
	for i, u := range urls {
		m := githubReleaseURL.FindStringSubmatch(u)
		if m == nil {
			return "", "", "", nil, false
		}
		if i == 0 {
			owner, repo, tag = m[1], m[2], m[3]
		} else if m[1] != owner || m[2] != repo || m[3] != tag {
			return "", "", "", nil, false
		}
		assets = append(assets, m[4])
	}
	return owner, repo, tag, assets, true
}

// splitTag derives the mise version and version_prefix from a release tag.
// mise strips a leading "v" by default so that needs no prefix.
func splitTag(tag string) (version, prefix string, ok bool) {
	m := tagVersion.FindStringSubmatch(tag)
	if m == nil {
		return "", "", false
	}
	prefix, version = m[1], m[2]
	if prefix == "v" || prefix == "" {
		prefix = ""
	}
	return version, prefix, true
}

func hostsOf(urls []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, raw := range urls {
		u, err := url.Parse(raw)
		if err != nil {
			continue
		}
		key := u.Host
		if u.Host == "github.com" {
			parts := strings.Split(strings.TrimPrefix(u.Path, "/"), "/")
			if len(parts) >= 2 {
				key = path.Join(u.Host, parts[0], parts[1])
			}
		}
		if !seen[key] {
			seen[key] = true
			out = append(out, key)
		}
	}
	sort.Strings(out)
	return out
}

func tarFormat(u string) string {
	switch {
	case strings.HasSuffix(u, ".tar.xz"), strings.HasSuffix(u, ".txz"):
		return "tar.xz"
	case strings.HasSuffix(u, ".tar.bz2"), strings.HasSuffix(u, ".tbz2"):
		return "tar.bz2"
	default:
		return "tar.gz"
	}
}

// distinct reports whether key yields more than one value across the platforms.
func distinct(platforms []v2.MisePlatform, key func(v2.MisePlatform) string) bool {
	for _, p := range platforms[1:] {
		if key(p) != key(platforms[0]) {
			return true
		}
	}
	return false
}
