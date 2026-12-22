package plan

import (
	"testing"

	v2 "github.com/chanzuckerberg/fogg/config/v2"
	"github.com/chanzuckerberg/fogg/plugins"
	"github.com/chanzuckerberg/fogg/util"
	"github.com/stretchr/testify/require"
)

var allPlatforms = []v2.MisePlatform{
	{Key: "linux-x64", OS: "linux", Arch: "amd64"},
	{Key: "linux-arm64", OS: "linux", Arch: "arm64"},
	{Key: "macos-arm64", OS: "darwin", Arch: "arm64"},
}

func assets(t *MiseTool) map[string]string {
	m := map[string]string{}
	for _, p := range t.Platforms {
		if p.AssetPattern != "" {
			m[p.Key] = p.AssetPattern
		} else {
			m[p.Key] = p.URL
		}
	}
	return m
}

func TestMapCustomPluginGithubZip(t *testing.T) {
	r := require.New(t)
	cp := &plugins.CustomPlugin{
		URL:    "https://github.com/terraform-linters/tflint/releases/download/v0.50.3/tflint_{{.OS}}_{{.Arch}}.zip",
		Format: plugins.TypePluginFormatZip,
	}
	tool, warns, err := MapCustomPluginToMise("tflint", cp, allPlatforms)
	r.NoError(err)
	r.Empty(warns)
	r.Equal("github:terraform-linters/tflint", tool.Backend)
	r.Equal("0.50.3", tool.Version)
	r.Empty(tool.VersionPrefix)
	r.Empty(tool.Bin)
	r.Zero(tool.StripComponents)
	r.Equal(map[string]string{
		"linux-x64":   "tflint_linux_amd64.zip",
		"linux-arm64": "tflint_linux_arm64.zip",
		"macos-arm64": "tflint_darwin_arm64.zip",
	}, assets(tool))
}

func TestMapCustomPluginGithubTarStrip(t *testing.T) {
	r := require.New(t)
	cp := &plugins.CustomPlugin{
		URL:       "https://github.com/rhysd/actionlint/releases/download/v1.7.1/actionlint_1.7.1_{{.OS}}_{{.Arch}}.tar.gz",
		Format:    plugins.TypePluginFormatTar,
		TarConfig: &plugins.TarConfig{StripComponents: 1},
	}
	tool, warns, err := MapCustomPluginToMise("actionlint", cp, allPlatforms)
	r.NoError(err)
	r.Empty(warns)
	r.Equal("github:rhysd/actionlint", tool.Backend)
	r.Equal("1.7.1", tool.Version)
	r.Equal(1, tool.StripComponents)
	r.Equal("actionlint_1.7.1_darwin_arm64.tar.gz", assets(tool)["macos-arm64"])
}

func TestMapCustomPluginGithubBin(t *testing.T) {
	r := require.New(t)
	cp := &plugins.CustomPlugin{
		URL:    "https://github.com/getsops/sops/releases/download/v3.9.0/sops-v3.9.0.{{.OS}}.{{.Arch}}",
		Format: plugins.TypePluginFormatBin,
	}
	tool, _, err := MapCustomPluginToMise("sops", cp, allPlatforms)
	r.NoError(err)
	r.Equal("github:getsops/sops", tool.Backend)
	r.Equal("sops", tool.Bin)
	r.Equal("3.9.0", tool.Version)
	r.Equal("sops-v3.9.0.linux.amd64", assets(tool)["linux-x64"])
}

func TestMapCustomPluginOsArchMap(t *testing.T) {
	r := require.New(t)
	cp := &plugins.CustomPlugin{
		URL:     "https://github.com/open-policy-agent/conftest/releases/download/v0.55.0/conftest_0.55.0_{{.OS}}_{{.Arch}}.tar.gz",
		Format:  plugins.TypePluginFormatTar,
		OsMap:   map[string]string{"linux": "Linux", "darwin": "Darwin"},
		ArchMap: map[string]string{"amd64": "x86_64", "arm64": "arm64"},
	}
	tool, warns, err := MapCustomPluginToMise("conftest", cp, allPlatforms)
	r.NoError(err)
	r.Empty(warns)
	// capitalisation from os_map is preserved verbatim
	r.Equal("conftest_0.55.0_Linux_x86_64.tar.gz", assets(tool)["linux-x64"])
	r.Equal("conftest_0.55.0_Darwin_arm64.tar.gz", assets(tool)["macos-arm64"])
}

func TestMapCustomPluginMapMissingEntries(t *testing.T) {
	r := require.New(t)
	cp := &plugins.CustomPlugin{
		URL:     "https://github.com/o/r/releases/download/v1.0.0/r_{{.OS}}_{{.Arch}}.tar.gz",
		Format:  plugins.TypePluginFormatTar,
		OsMap:   map[string]string{"linux": "Linux"},
		ArchMap: map[string]string{"amd64": "x86_64"},
	}
	tool, warns, err := MapCustomPluginToMise("r", cp, allPlatforms)
	r.NoError(err)
	r.NotNil(tool)
	r.Contains(warns, "os darwin (mise platform macos-arm64) not found in os_map")
	r.Contains(warns, "arch arm64 (mise platform linux-arm64) not found in arch_map")
	// falls back to the fogg name, like CustomPlugin.Install does
	r.Equal("r_darwin_arm64.tar.gz", assets(tool)["macos-arm64"])
}

func TestMapCustomPluginHardcodedAsset(t *testing.T) {
	r := require.New(t)
	cp := &plugins.CustomPlugin{
		URL:    "https://github.com/o/r/releases/download/v1.0.0/r_x86_64.tar.gz",
		Format: plugins.TypePluginFormatTar,
	}
	tool, warns, err := MapCustomPluginToMise("r", cp, allPlatforms)
	r.NoError(err)
	r.NotNil(tool)
	r.Len(warns, 1)
	r.Contains(warns[0], "does not vary by platform")

	// a single platform cannot vary
	_, warns, err = MapCustomPluginToMise("r", cp, allPlatforms[:1])
	r.NoError(err)
	r.Empty(warns)
}

func TestMapCustomPluginTagPrefix(t *testing.T) {
	r := require.New(t)
	cp := &plugins.CustomPlugin{
		URL:    "https://github.com/o/r/releases/download/r-v2.3.4/r_{{.OS}}_{{.Arch}}.tar.gz",
		Format: plugins.TypePluginFormatTar,
	}
	tool, _, err := MapCustomPluginToMise("r", cp, allPlatforms)
	r.NoError(err)
	r.Equal("github:o/r", tool.Backend)
	r.Equal("2.3.4", tool.Version)
	r.Equal("r-v", tool.VersionPrefix)

	// bare tag without v
	cp.URL = "https://github.com/o/r/releases/download/2.3.4/r_{{.OS}}.tgz"
	tool, _, err = MapCustomPluginToMise("r", cp, allPlatforms)
	r.NoError(err)
	r.Equal("2.3.4", tool.Version)
	r.Empty(tool.VersionPrefix)
}

func TestMapCustomPluginHTTP(t *testing.T) {
	r := require.New(t)
	cp := &plugins.CustomPlugin{
		URL:       "https://releases.example.com/tool/1.2.3/tool_{{.OS}}_{{.Arch}}.tar.gz",
		Format:    plugins.TypePluginFormatTar,
		TarConfig: &plugins.TarConfig{StripComponents: 2},
	}
	tool, warns, err := MapCustomPluginToMise("tool", cp, allPlatforms)
	r.NoError(err)
	r.Empty(warns)
	r.Equal("http:tool", tool.Backend)
	r.Equal("1.2.3", tool.Version)
	r.Equal("tar.gz", tool.Format)
	r.Equal(2, tool.StripComponents)
	r.Equal("https://releases.example.com/tool/1.2.3/tool_linux_arm64.tar.gz", assets(tool)["linux-arm64"])

	cp.Format = plugins.TypePluginFormatZip
	cp.TarConfig = nil
	tool, _, _ = MapCustomPluginToMise("tool", cp, allPlatforms)
	r.Equal("zip", tool.Format)

	cp.Format = plugins.TypePluginFormatBin
	tool, _, _ = MapCustomPluginToMise("tool", cp, allPlatforms)
	r.Equal("tool", tool.Bin)
	r.Empty(tool.Format)

	cp.Format = plugins.TypePluginFormatTar
	cp.URL = "https://releases.example.com/tool/1.2.3/tool_{{.OS}}_{{.Arch}}.tar.xz"
	tool, _, _ = MapCustomPluginToMise("tool", cp, allPlatforms)
	r.Equal("tar.xz", tool.Format)
}

func TestMapCustomPluginMixedGithubTagsFallBack(t *testing.T) {
	r := require.New(t)
	// tag varies by platform -> cannot be one github tool; falls back to http
	cp := &plugins.CustomPlugin{
		URL:    "https://github.com/o/r/releases/download/v1.0.0-{{.OS}}/r_1.0.0_{{.OS}}.tar.gz",
		Format: plugins.TypePluginFormatTar,
	}
	tool, warns, err := MapCustomPluginToMise("r", cp, allPlatforms)
	r.NoError(err)
	r.NotNil(tool)
	r.Equal("http:r", tool.Backend)
	r.Equal("1.0.0", tool.Version)
	r.NotEmpty(warns)
}

func TestMapCustomPluginUnmapped(t *testing.T) {
	r := require.New(t)
	cp := &plugins.CustomPlugin{
		URL:    "https://example.com/latest/tool_{{.OS}}_{{.Arch}}",
		Format: plugins.TypePluginFormatBin,
	}
	tool, warns, err := MapCustomPluginToMise("tool", cp, allPlatforms)
	r.NoError(err)
	r.Nil(tool)
	r.Len(warns, 1)
	r.Contains(warns[0], "cannot derive a version")

	tool, warns, err = MapCustomPluginToMise("tool", nil, allPlatforms)
	r.NoError(err)
	r.Nil(tool)
	r.NotEmpty(warns)
}

func TestMapCustomPluginBadTemplate(t *testing.T) {
	cp := &plugins.CustomPlugin{URL: "https://x/{{.Nope", Format: plugins.TypePluginFormatBin}
	_, _, err := MapCustomPluginToMise("x", cp, allPlatforms)
	require.Error(t, err)
}

func miseConfig(enabled bool, custom map[string]*plugins.CustomPlugin, tools *v2.Tools) *v2.Config {
	return &v2.Config{
		Version:  2,
		Mise:     &v2.MiseConfig{Enabled: util.Ptr(enabled)},
		Defaults: v2.Defaults{Common: v2.Common{Tools: tools}},
		Plugins:  v2.Plugins{CustomPlugins: custom},
	}
}

func TestBuildMiseDisabled(t *testing.T) {
	r := require.New(t)
	p := &Plan{Version: "1.2.3"}
	m, err := p.buildMise(miseConfig(false, nil, nil))
	r.NoError(err)
	r.Equal(Mise{}, m)
	m, err = p.buildMise(&v2.Config{})
	r.NoError(err)
	r.False(m.Enabled)
}

func TestBuildMiseEnabled(t *testing.T) {
	r := require.New(t)
	p := &Plan{Version: "0.95.4"}
	custom := map[string]*plugins.CustomPlugin{
		"zeta":  {URL: "https://github.com/o/zeta/releases/download/v1.0.0/zeta_{{.OS}}_{{.Arch}}.tar.gz", Format: plugins.TypePluginFormatTar},
		"alpha": {URL: "https://github.com/o/alpha/releases/download/v2.0.0/alpha_{{.OS}}_{{.Arch}}", Format: plugins.TypePluginFormatBin},
		"nover": {URL: "https://example.com/nover_{{.OS}}", Format: plugins.TypePluginFormatBin},
	}
	tools := &v2.Tools{TerraformLock: &v2.TerraformLock{Platforms: []string{"linux_amd64", "windows_amd64"}}}
	m, err := p.buildMise(miseConfig(true, custom, tools))
	r.NoError(err)
	r.True(m.Enabled)
	r.Equal([]string{"linux-x64", "windows-x64"}, m.Platforms)

	names := []string{}
	for _, tl := range m.Tools {
		names = append(names, tl.Name)
	}
	r.Equal([]string{"fogg", "alpha", "zeta"}, names) // nover is unmapped

	fogg := m.Tools[0]
	r.Equal("github:vincenthsh/fogg", fogg.Backend)
	r.Equal("0.95.4", fogg.Version)
	// no windows release assets
	r.Equal([]MiseToolPlatform{{Key: "linux-x64", AssetPattern: "fogg_0.95.4_linux_amd64.tar.gz"}}, fogg.Platforms)

	joined := ""
	for _, w := range m.Warnings {
		joined += w + "\n"
	}
	r.Contains(joined, "no release assets for mise platform windows-x64")
	r.Contains(joined, "nover: cannot derive a version")
}

func TestBuildMiseUnmappablePlatform(t *testing.T) {
	r := require.New(t)
	p := &Plan{Version: "1.0.0"}
	tools := &v2.Tools{TerraformLock: &v2.TerraformLock{Platforms: []string{"freebsd_amd64"}}}
	_, err := p.buildMise(miseConfig(true, nil, tools))
	r.Error(err)
	r.Contains(err.Error(), "freebsd_amd64")
}

func TestResolveTerraformLockFsMirrorPlan(t *testing.T) {
	r := require.New(t)
	mk := func(enabled bool, mirror *string) *v2.Config {
		return &v2.Config{Defaults: v2.Defaults{Common: v2.Common{Tools: &v2.Tools{TerraformLock: &v2.TerraformLock{Enabled: util.Ptr(enabled), FsMirror: mirror}}}}}
	}
	r.Equal("", resolveTerraformLock(mk(true, nil)).FsMirror)
	r.Equal("$(HOME)/m", resolveTerraformLock(mk(true, util.Ptr("~/m"))).FsMirror)
	r.Equal("$(REPO_ROOT)/m", resolveTerraformLock(mk(true, util.Ptr("m"))).FsMirror)
	r.Equal("/m", resolveTerraformLock(mk(true, util.Ptr("/m"))).FsMirror)
	r.Equal(TerraformLock{}, resolveTerraformLock(mk(false, util.Ptr("/m"))))
}

func TestMapCustomPluginArchNotInURL(t *testing.T) {
	r := require.New(t)
	// conftest style: lowercase {{.OS}} with a hardcoded x86_64
	cp := &plugins.CustomPlugin{
		URL:    "https://github.com/open-policy-agent/conftest/releases/download/v0.55.0/conftest_0.55.0_{{.OS}}_x86_64.tar.gz",
		Format: plugins.TypePluginFormatTar,
	}
	tool, warns, err := MapCustomPluginToMise("conftest", cp, allPlatforms)
	r.NoError(err)
	r.NotNil(tool)
	r.Len(warns, 1)
	r.Contains(warns[0], "does not vary by arch")
	r.Equal("conftest_0.55.0_linux_x86_64.tar.gz", assets(tool)["linux-arm64"])
}

func TestMapCustomPluginOSNotInURL(t *testing.T) {
	r := require.New(t)
	cp := &plugins.CustomPlugin{
		URL:    "https://github.com/o/r/releases/download/v1.0.0/r_{{.Arch}}.tar.gz",
		Format: plugins.TypePluginFormatTar,
	}
	_, warns, err := MapCustomPluginToMise("r", cp, allPlatforms)
	r.NoError(err)
	r.Len(warns, 1)
	r.Contains(warns[0], "does not vary by os")
}

func TestMapCustomPluginUppercaseVPrefix(t *testing.T) {
	r := require.New(t)
	cp := &plugins.CustomPlugin{
		URL:    "https://github.com/o/r/releases/download/V1.2.3/r_{{.OS}}_{{.Arch}}.tar.gz",
		Format: plugins.TypePluginFormatTar,
	}
	tool, warns, err := MapCustomPluginToMise("r", cp, allPlatforms)
	r.NoError(err)
	r.Empty(warns)
	r.Equal("1.2.3", tool.Version)
	r.Equal("V", tool.VersionPrefix)
}

func TestFoggMiseToolSkipsDevBuilds(t *testing.T) {
	r := require.New(t)
	for _, v := range []string{"undefined-pre+undefined.dirty", "0.95.4-pre+abc.dirty", ""} {
		tool, warns := foggMiseTool(v, allPlatforms)
		r.Nil(tool, v)
		r.Len(warns, 1, v)
	}
	tool, warns := foggMiseTool("0.95.4", allPlatforms)
	r.NotNil(tool)
	r.Empty(warns)
}

func TestBuildMiseDuplicateBackend(t *testing.T) {
	r := require.New(t)
	p := &Plan{Version: "0.95.4"}
	custom := map[string]*plugins.CustomPlugin{
		"terratest_log_parser": {URL: "https://github.com/gruntwork-io/terratest/releases/download/v0.47.0/terratest_log_parser_{{.OS}}_{{.Arch}}", Format: plugins.TypePluginFormatBin},
		"pick-instance-id":     {URL: "https://github.com/gruntwork-io/terratest/releases/download/v0.47.0/pick-instance-id_{{.OS}}_{{.Arch}}", Format: plugins.TypePluginFormatBin},
	}
	_, err := p.buildMise(miseConfig(true, custom, nil))
	r.Error(err)
	r.Contains(err.Error(), "github:gruntwork-io/terratest")
}
