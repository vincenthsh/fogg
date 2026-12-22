package v2

import (
	"testing"

	"github.com/chanzuckerberg/fogg/util"
	"github.com/stretchr/testify/require"
)

func lockTools(enabled bool, fsMirror *string, platforms ...string) *Tools {
	return &Tools{TerraformLock: &TerraformLock{Enabled: util.Ptr(enabled), Platforms: platforms, FsMirror: fsMirror}}
}

func TestResolveMiseEnabled(t *testing.T) {
	r := require.New(t)
	r.False(ResolveMiseEnabled(nil))
	r.False(ResolveMiseEnabled(&Config{}))
	r.False(ResolveMiseEnabled(&Config{Mise: &MiseConfig{}}))
	r.False(ResolveMiseEnabled(&Config{Mise: &MiseConfig{Enabled: util.Ptr(false)}}))
	r.True(ResolveMiseEnabled(&Config{Mise: &MiseConfig{Enabled: util.Ptr(true)}}))
}

func TestResolveMisePlatforms(t *testing.T) {
	r := require.New(t)

	got, err := ResolveMisePlatforms(Common{})
	r.NoError(err)
	keys := []string{}
	for _, p := range got {
		keys = append(keys, p.Key)
	}
	r.Equal([]string{"linux-x64", "linux-arm64", "macos-arm64"}, keys)

	all := Common{Tools: lockTools(true, nil, "linux_amd64", "linux_arm64", "darwin_amd64", "darwin_arm64", "windows_amd64", "linux_amd64")}
	got, err = ResolveMisePlatforms(all)
	r.NoError(err)
	keys = nil
	for _, p := range got {
		keys = append(keys, p.Key)
	}
	r.Equal([]string{"linux-x64", "linux-arm64", "macos-x64", "macos-arm64", "windows-x64"}, keys)
	r.Equal("darwin", got[3].OS)
	r.Equal("arm64", got[3].Arch)

	_, err = ResolveMisePlatforms(Common{Tools: lockTools(true, nil, "freebsd_amd64")})
	r.Error(err)
	r.Contains(err.Error(), "freebsd_amd64")
}

func TestRenderFsMirrorPath(t *testing.T) {
	r := require.New(t)
	r.Equal("/opt/mirror", RenderFsMirrorPath("/opt/mirror"))
	r.Equal("$(HOME)/.terraform.d/provider-mirror", RenderFsMirrorPath("~/.terraform.d/provider-mirror"))
	r.Equal("$(HOME)", RenderFsMirrorPath("~"))
	r.Equal("$(REPO_ROOT)/mirror/dir", RenderFsMirrorPath("mirror/dir"))
	r.Equal("$(REPO_ROOT)/mirror", RenderFsMirrorPath("./mirror"))
}

func TestResolveTerraformLockFsMirror(t *testing.T) {
	r := require.New(t)
	r.Nil(ResolveTerraformLock(Common{}).FsMirror)
	got := ResolveTerraformLock(Common{Tools: lockTools(true, util.Ptr("~/m"))})
	r.NotNil(got.FsMirror)
	r.Equal("~/m", *got.FsMirror)
}

func TestValidateMise(t *testing.T) {
	r := require.New(t)
	cfg := func(enabled bool, tools *Tools) *Config {
		return &Config{
			Mise:     &MiseConfig{Enabled: util.Ptr(enabled)},
			Defaults: Defaults{Common: Common{Tools: tools}},
		}
	}
	r.NoError(cfg(true, nil).ValidateMise())
	r.NoError(cfg(true, lockTools(true, nil, "linux_amd64", "darwin_arm64")).ValidateMise())
	// not enabled: unmappable platforms are not mise's problem
	r.NoError(cfg(false, lockTools(true, nil, "freebsd_amd64")).ValidateMise())

	err := cfg(true, lockTools(false, nil, "freebsd_amd64")).ValidateMise()
	r.Error(err)
	r.Contains(err.Error(), "freebsd_amd64")
	r.Contains(err.Error(), "mise")
}

func TestValidateFsMirror(t *testing.T) {
	r := require.New(t)
	cfg := func(tools *Tools) *Config {
		return &Config{Defaults: Defaults{Common: Common{Tools: tools}}}
	}
	r.NoError(cfg(lockTools(true, util.Ptr("~/mirror"))).ValidateToolsTerraformLock())
	r.NoError(cfg(lockTools(true, util.Ptr("/abs/mirror"))).ValidateToolsTerraformLock())
	r.NoError(cfg(lockTools(true, util.Ptr("rel/mirror"))).ValidateToolsTerraformLock())

	err := cfg(lockTools(true, util.Ptr("  "))).ValidateToolsTerraformLock()
	r.Error(err)
	r.Contains(err.Error(), "fs_mirror must not be empty")

	err = cfg(lockTools(false, util.Ptr("~/mirror"))).ValidateToolsTerraformLock()
	r.Error(err)
	r.Contains(err.Error(), "fs_mirror has no effect")

	// misplaced keeps being rejected
	c := cfg(nil)
	c.Global = Component{Common: Common{Tools: lockTools(true, util.Ptr("~/m"))}}
	err = c.ValidateToolsTerraformLock()
	r.Error(err)
	r.Contains(err.Error(), "can only be set under defaults.tools")
}
