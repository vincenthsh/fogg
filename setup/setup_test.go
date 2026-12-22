package setup

import (
	"testing"

	v2 "github.com/chanzuckerberg/fogg/config/v2"
	"github.com/chanzuckerberg/fogg/plugins"
	"github.com/chanzuckerberg/fogg/util"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/require"
)

func TestSetupSkipsCustomPluginsWhenMiseEnabled(t *testing.T) {
	r := require.New(t)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())

	// an unreachable URL: if Setup tried to install it the call would fail
	conf := &v2.Config{
		Mise: &v2.MiseConfig{Enabled: util.Ptr(true)},
		Plugins: v2.Plugins{CustomPlugins: map[string]*plugins.CustomPlugin{
			"tool": {URL: "http://127.0.0.1:1/tool_{{.OS}}_{{.Arch}}", Format: plugins.TypePluginFormatBin},
		}},
	}
	fs := afero.NewMemMapFs()
	r.NoError(Setup(fs, conf))

	exists, err := afero.DirExists(fs, plugins.CustomPluginDir)
	r.NoError(err)
	r.False(exists)
}

func TestSetupInstallsCustomPluginsWhenMiseDisabled(t *testing.T) {
	r := require.New(t)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())

	conf := &v2.Config{
		Plugins: v2.Plugins{CustomPlugins: map[string]*plugins.CustomPlugin{
			"tool": {URL: "http://127.0.0.1:1/tool", Format: plugins.TypePluginFormatBin},
		}},
	}
	// installation is attempted (and fails to connect), proving the skip is mise specific
	r.Error(Setup(afero.NewMemMapFs(), conf))
}
