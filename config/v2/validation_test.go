package v2

import (
	"fmt"
	"testing"

	"github.com/chanzuckerberg/fogg/util"
	"github.com/jinzhu/copier"
	"github.com/runatlantis/atlantis/server/core/config/raw"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/require"
)

func Test_nonEmptyString(t *testing.T) {
	r := require.New(t)

	empty := ""
	nonEmpty := "foo"
	r.True(nonEmptyString(&nonEmpty))
	r.False(nonEmptyString(&empty))
	r.False(nonEmptyString(nil))
}

func TestValidateOwnersAccount(t *testing.T) {
	// this will serve as a test for all the fuctions that use validateInheritedStringField, since they are equivalent

	r := require.New(t)
	foo := "foo@example.com"

	// acct owner

	c := confAcctOwner(foo, foo)

	// Both defaults and acct are set
	r.Nil(c.validateInheritedStringField("owner", OwnerGetter, nonEmptyString).ErrorOrNil())

	// defaults unset, still valid
	c = confAcctOwner("", foo)
	r.NoError(c.validateInheritedStringField("owner", OwnerGetter, nonEmptyString).ErrorOrNil())

	// both unset, no longer valid
	c = confAcctOwner("", "")
	r.Equal(2, c.validateInheritedStringField("owner", OwnerGetter, nonEmptyString).Len())
}

func TestValidateOwnersComponent(t *testing.T) {
	foo := "foo@example.com"

	var cases = []struct {
		label  string
		def    string
		env    string
		comp   string
		errNil bool
		errz   int
	}{
		{"all set", foo, foo, foo, true, 0},
		{"def unset", "", foo, foo, true, 0},
		{"env unset", foo, "", foo, true, 0},
		{"comp unset", foo, foo, "", true, 0},
		{"def & env unset", "", "", foo, true, 0},
		{"def & comp unset", "", foo, "", true, 0},
		{"all unset", "", "", "", false, 1},
	}

	for _, test := range cases {
		tt := test
		t.Run(tt.label, func(t *testing.T) {
			r := require.New(t)
			c := confComponentOwner(tt.def, tt.env, tt.comp)
			e := c.validateInheritedStringField("owner", OwnerGetter, nonEmptyString)
			if tt.errNil {
				r.NoError(e.ErrorOrNil())
			} else {
				r.NotNil(e)
				r.Equal(tt.errz, e.Len())
			}
		})
	}
}

func TestValidateBackends(t *testing.T) {
	var cases = []struct {
		kind    string
		wantErr bool
	}{
		{"invalid", true},
		{"s3", false},
		{"remote", false},
	}

	for _, test := range cases {
		tt := test
		t.Run(tt.kind, func(t *testing.T) {
			r := require.New(t)
			fs, _, e := util.TestFs()
			r.NoError(e)
			c := confBackendKind(t, tt.kind)
			_, err := c.Validate(fs)
			if tt.wantErr {
				r.Error(err)
			} else {
				r.NoError(err)
			}
		})
	}
}

func confBackendKind(t *testing.T, kind string) Config {
	r := require.New(t)
	base := Config{
		Version: 2,
		Defaults: Defaults{
			Common{
				Owner: util.StrPtr("foo@example.com"),
				Backend: &Backend{
					Kind:    util.StrPtr(kind),
					Bucket:  util.StrPtr("foo"),
					Region:  util.StrPtr("foo"),
					Profile: util.StrPtr("foo"),
				},
				Project:          util.StrPtr("foo"),
				TerraformVersion: util.StrPtr("1.1.1"),
			},
		},
	}

	if kind == "remote" {
		var remote Config
		err := copier.Copy(&remote, &base)
		r.NoError(err)

		remote.Defaults.Common.Backend = &Backend{
			Kind:         util.StrPtr("remote"),
			HostName:     util.StrPtr("example.com"),
			Organization: util.StrPtr("example"),
		}
		return remote
	}

	return base
}

func confAcctOwner(def, acct string) Config {
	return Config{
		Defaults: Defaults{
			Common{
				Owner: &def,
				Backend: &Backend{
					Bucket:  util.StrPtr("foo"),
					Region:  util.StrPtr("foo"),
					Profile: util.StrPtr("foo"),
				},
			},
		},
		Accounts: map[string]Account{
			"foo": {
				Common{
					Owner: util.StrPtr(acct),
				},
			},
		},
		Global: Component{
			Common: Common{
				Owner: util.StrPtr(acct),
			},
		},
	}
}

func confComponentOwner(def, env, component string) Config {
	return Config{
		Defaults: Defaults{
			Common{
				Owner: util.StrPtr(def),
				Backend: &Backend{
					Bucket:  util.StrPtr("foo"),
					Region:  util.StrPtr("foo"),
					Profile: util.StrPtr("foo"),
				},
			},
		},
		Envs: map[string]Env{
			"bar": {
				Common: Common{
					Owner: util.StrPtr(env),
				},
				Components: map[string]Component{
					"bam": {
						Common: Common{
							Owner: util.StrPtr(component),
						},
					},
				},
			},
		},
		Global: Component{
			Common: Common{
				Owner: util.StrPtr("foo"),
			},
		},
	}
}

func TestResolveStringArray(t *testing.T) {
	r := require.New(t)
	def := []string{"foo"}
	override := []string{"bar"}

	result := ResolveStringArray(def, override)
	r.Len(result, 1)
	r.Equal("bar", result[0])

	override = nil

	result2 := ResolveStringArray(def, override)
	r.Len(result2, 1)
	r.Equal("foo", result2[0])
}

func TestValidateAWSProvider(t *testing.T) {
	validProfile := &AWSProvider{
		AccountID: util.JSONNumberPtr(123456),
		Profile:   util.StrPtr("my-profile"),
		Region:    util.StrPtr("us-sw-12"),
		CommonProvider: CommonProvider{
			Version: util.StrPtr("1.1.1"),
		},
	}

	invalidNothing := &AWSProvider{}
	invalidBoth := &AWSProvider{
		AccountID: util.JSONNumberPtr(123456),
		Profile:   util.StrPtr("my-profile-name"),
		Role:      util.StrPtr("my-role-name"),
		Region:    util.StrPtr("us-sw-12"),
		CommonProvider: CommonProvider{
			Version: util.StrPtr("1.1.1"),
		},
	}

	validRole := &AWSProvider{
		AccountID: util.JSONNumberPtr(123456),
		Role:      util.StrPtr("my-role-name"),
		Region:    util.StrPtr("us-sw-12"),
		CommonProvider: CommonProvider{
			Version: util.StrPtr("1.1.1"),
		},
	}

	type args struct {
		p         *AWSProvider
		component string
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{"valid profile", args{validProfile, "valid"}, false},
		{"invalid", args{invalidNothing, "invalid"}, true},
		{"valid role", args{validRole, "valid-role"}, false},
		{"invalid both", args{invalidBoth, "invalid-both"}, true},
	}
	for _, test := range tests {
		tt := test
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidateAWSProvider(tt.args.p, tt.args.component); (err != nil) != tt.wantErr {
				t.Errorf("ValidateAWSProvider() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateGenericProvider(t *testing.T) {
	validGeneric := &GenericProvider{
		Source: "foo",
		CommonProvider: CommonProvider{
			Version: util.StrPtr("1.1.1"),
		},
	}
	validAssumeRole := &GenericProvider{
		Source: "foo",
		CommonProvider: CommonProvider{
			Version: util.StrPtr("1.1.1"),
		},
		Config: map[string]any{
			"assume_role": map[string]any{
				"role": "foo",
			},
		},
	}

	invalidNothing := &GenericProvider{}
	invalidSource := &GenericProvider{
		Source: "",
	}
	invalidAssumeRoleNothing := &GenericProvider{
		Source: "foo",
		CommonProvider: CommonProvider{
			Version: util.StrPtr("1.1.1"),
		},
		Config: map[string]any{
			"assume_role": map[string]string{},
		},
	}
	invalidAssumeRoleConfig := &GenericProvider{
		Source: "foo",
		CommonProvider: CommonProvider{
			Version: util.StrPtr("1.1.1"),
		},
		Config: map[string]any{
			"assume_role": map[string]string{
				"foo": "bar",
			},
		},
	}

	type args struct {
		p         *GenericProvider
		component string
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{"valid generic", args{validGeneric, "valid"}, false},
		{"invalid generic nothing", args{invalidNothing, "invalid"}, true},
		{"invalid generic source", args{invalidSource, "invalid"}, true},
		{"valid generic assume_role", args{validAssumeRole, "valid-role"}, false},
		{"invalid generic assume_role nothing", args{invalidAssumeRoleNothing, "invalid-nothing"}, true},
		{"invalid generic assume_role missing role", args{invalidAssumeRoleConfig, "invalid-role-missing"}, true},
	}
	for _, test := range tests {
		tt := test
		t.Run(tt.name, func(t *testing.T) {
			assert := require.New(t)
			err := tt.args.p.Validate("generic", tt.args.component)

			if tt.wantErr {
				assert.Error(err)
			} else {
				assert.NoError(err)
			}
			// t.Errorf("genericProvider.Validate() error = %v, wantErr %v", err, tt.wantErr)
		})
	}
}

func TestConfig_ValidateAWSProviders(t *testing.T) {
	tests := []struct {
		fileName string
		wantErr  bool
	}{
		{"v2_full_yaml", false},
		{"v2_minimal_valid_yaml", false},
		{"v2_invalid_aws_provider_yaml", true},
	}
	for _, test := range tests {
		tt := test
		t.Run(tt.fileName, func(t *testing.T) {
			r := require.New(t)
			fs, _, e := util.TestFs()
			r.NoError(e)

			b, e := util.TestFile(tt.fileName)
			r.NoError(e)
			e = afero.WriteFile(fs, "fogg.yml", b, 0644)
			r.NoError(e)

			c, e := ReadConfig(fs, b, "fogg.yml")
			r.NoError(e)
			r.NotNil(c)

			if err := c.ValidateAWSProviders(); (err != nil) != tt.wantErr {
				t.Errorf("Config.ValidateAWSProviders() error = %v, wantErr %v (err != nil) %v", err, tt.wantErr, (err != nil))
			}
		})
	}
}

func TestConfig_ValidateTravis(t *testing.T) {
	tests := []struct {
		fileName string
		wantErr  bool
	}{
		{"v2_invalid_travis_command_yaml", true},
	}
	for _, test := range tests {
		tt := test
		t.Run(tt.fileName, func(t *testing.T) {
			r := require.New(t)
			fs, _, e := util.TestFs()
			r.NoError(e)

			b, e := util.TestFile(tt.fileName)
			r.NoError(e)
			e = afero.WriteFile(fs, "fogg.yml", b, 0644)
			r.NoError(e)

			c, e := ReadConfig(fs, b, "fogg.yml")
			r.NoError(e)

			if err := c.ValidateTravis(); (err != nil) != tt.wantErr {
				t.Errorf("Config.ValidateTravis() error = %v, wantErr %v (err != nil) %v", err, tt.wantErr, (err != nil))
			}
		})
	}
}

func TestFailOnTF11(t *testing.T) {
	r := require.New(t)

	conf := confAcctOwner("foo", "bar")
	conf.Modules = map[string]Module{}

	conf.Modules["bad_tf_version"] = Module{
		TerraformVersion: util.StrPtr("0.11.0"),
	}

	err := conf.validateModules()
	r.Error(err, "fogg only supports tf versions >= 0.12.0 but 0.11.0 was provided")
}

func TestValidateBackend(t *testing.T) {
	validS3 := &Backend{
		Kind:    util.StrPtr("s3"),
		Bucket:  util.StrPtr("bucket"),
		Profile: util.StrPtr("profile"),
		Region:  util.StrPtr("region"),
	}

	invalidS3 := &Backend{
		Kind: util.StrPtr("s3"),
	}

	validRemote := &Backend{
		Kind:         util.StrPtr("remote"),
		HostName:     util.StrPtr("example.com"),
		Organization: util.StrPtr("org"),
	}

	invalidRemote := &Backend{
		Kind: util.StrPtr("remote"),
	}

	tests := []struct {
		name    string
		backend *Backend
		wantErr bool
	}{
		{"valid-s3", validS3, false},
		{"invalid-s3", invalidS3, true},
		{"valid-remote", validRemote, false},
		{"invalid-remote", invalidRemote, true},
	}
	for _, test := range tests {
		tt := test
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidateBackend(tt.backend, tt.name); (err != nil) != tt.wantErr {
				t.Errorf("ValidateBackend() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateFileDependencies(t *testing.T) {
	r := require.New(t)
	fs := afero.NewMemMapFs()

	// Create test files
	err := afero.WriteFile(fs, "file1.txt", []byte("test"), 0644)
	r.NoError(err)
	err = afero.WriteFile(fs, "file2.txt", []byte("test"), 0644)
	r.NoError(err)
	err = afero.WriteFile(fs, "fileTest.txt", []byte("test"), 0644)
	r.NoError(err)
	err = afero.WriteFile(fs, "file-test.txt", []byte("test"), 0644)
	r.NoError(err)

	var cases = []struct {
		label   string
		config  *Config
		wantErr bool
	}{
		{
			label: "valid config",
			config: &Config{
				Defaults: Defaults{
					Common: Common{
						DependsOn: &DependsOn{
							Files: []string{"file1.txt", "file2.txt"},
						},
					},
				},
				Envs: map[string]Env{
					"dev": {
						Common: Common{
							DependsOn: &DependsOn{
								Files: []string{"file1.txt"},
							},
						},
						Components: map[string]Component{
							"web": {
								Common: Common{
									DependsOn: &DependsOn{
										Files: []string{"file2.txt"},
									},
								},
							},
						},
					},
				},
			},
			wantErr: false,
		},
		{
			label: "invalid config",
			config: &Config{
				Envs: map[string]Env{
					"dev": {
						Components: map[string]Component{
							"web": {
								Common: Common{
									DependsOn: &DependsOn{
										Files: []string{"fileTest.txt", "file-test.txt"},
									},
								},
							},
						},
					},
				},
			},
			wantErr: true,
		},
	}

	for _, test := range cases {
		tt := test
		t.Run(tt.label, func(t *testing.T) {
			if err := tt.config.ValidateFileDependencies(fs); (err != nil) != tt.wantErr {
				t.Errorf("Config.ValidateFileDependencies(fs) error = %v, wantErr %v (err != nil) %v", err, tt.wantErr, (err != nil))
			}
		})
	}
}

func TestValidateAtlantisCustomWorkflows(t *testing.T) {
	withWorkflows := func(names ...string) *Tools {
		workflows := map[string]raw.Workflow{}
		for _, n := range names {
			workflows[n] = raw.Workflow{}
		}
		return &Tools{Atlantis: &Atlantis{RepoCfg: raw.RepoCfg{Workflows: workflows}}}
	}
	withCustomWorkflow := func(name string) *Tools {
		return &Tools{Atlantis: &Atlantis{CustomWorkflow: util.Ptr(name)}}
	}

	var cases = []struct {
		label   string
		config  *Config
		wantErr bool
	}{
		{
			label: "no custom workflow",
			config: &Config{
				Envs: map[string]Env{
					"dev": {Components: map[string]Component{"web": {}}},
				},
			},
			wantErr: false,
		},
		{
			label: "declared workflow set on env and component",
			config: &Config{
				Defaults: Defaults{Common: Common{Tools: withWorkflows("env-wf", "comp-wf")}},
				Envs: map[string]Env{
					"dev": {
						Common: Common{Tools: withCustomWorkflow("env-wf")},
						Components: map[string]Component{
							"web": {Common: Common{Tools: withCustomWorkflow("comp-wf")}},
							"api": {},
						},
					},
				},
			},
			wantErr: false,
		},
		{
			label: "undeclared workflow",
			config: &Config{
				Defaults: Defaults{Common: Common{Tools: withWorkflows("comp-wf")}},
				Envs: map[string]Env{
					"dev": {Components: map[string]Component{
						"web": {Common: Common{Tools: withCustomWorkflow("typo-wf")}},
					}},
				},
			},
			wantErr: true,
		},
		{
			label: "no workflows declared",
			config: &Config{
				Envs: map[string]Env{
					"dev": {Components: map[string]Component{
						"web": {Common: Common{Tools: withCustomWorkflow("comp-wf")}},
					}},
				},
			},
			wantErr: true,
		},
	}

	for _, test := range cases {
		tt := test
		t.Run(tt.label, func(t *testing.T) {
			if err := tt.config.ValidateAtlantisCustomWorkflows(); (err != nil) != tt.wantErr {
				t.Errorf("Config.ValidateAtlantisCustomWorkflows() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateToolsTerraformLock(t *testing.T) {
	lock := func(enabled bool, platforms ...string) *Tools {
		return &Tools{TerraformLock: &TerraformLock{Enabled: util.Ptr(enabled), Platforms: platforms}}
	}
	version := func(v string) Common {
		return Common{TerraformVersion: util.Ptr(v)}
	}
	cdktf := ComponentKindCDKTF
	terraconstruct := ComponentKindTerraConstruct

	var cases = []struct {
		label   string
		config  *Config
		wantErr string
	}{
		{
			label: "not configured",
			config: &Config{
				Defaults: Defaults{Common: version("1.3.0")},
			},
		},
		{
			label: "enabled with default platforms",
			config: &Config{
				Defaults: Defaults{Common: Common{TerraformVersion: util.Ptr("1.4.0"), Tools: lock(true)}},
				Accounts: map[string]Account{"acct": {}},
				Envs: map[string]Env{
					"dev": {Components: map[string]Component{"web": {Common: version("1.7.5")}}},
				},
			},
		},
		{
			label: "disabled ignores old terraform",
			config: &Config{
				Defaults: Defaults{Common: Common{TerraformVersion: util.Ptr("1.3.0"), Tools: lock(false)}},
			},
		},
		{
			label: "set below defaults",
			config: &Config{
				Defaults: Defaults{Common: version("1.7.5")},
				Envs: map[string]Env{
					"dev": {Components: map[string]Component{"web": {Common: Common{Tools: lock(true)}}}},
				},
			},
			wantErr: "can only be set under defaults.tools, found in envs/dev/web",
		},
		{
			label: "set on env",
			config: &Config{
				Defaults: Defaults{Common: version("1.7.5")},
				Envs:     map[string]Env{"dev": {Common: Common{Tools: lock(false)}}},
			},
			wantErr: "found in envs/dev",
		},
		{
			label: "set on account",
			config: &Config{
				Defaults: Defaults{Common: version("1.7.5")},
				Accounts: map[string]Account{"acct": {Common: Common{Tools: lock(true)}}},
			},
			wantErr: "found in accounts/acct",
		},
		{
			label: "set on global",
			config: &Config{
				Defaults: Defaults{Common: version("1.7.5")},
				Global:   Component{Common: Common{Tools: lock(true)}},
			},
			wantErr: "found in global",
		},
		{
			label: "invalid platform",
			config: &Config{
				Defaults: Defaults{Common: Common{TerraformVersion: util.Ptr("1.7.5"), Tools: lock(true, "linux_amd64", "Linux-AMD64")}},
			},
			wantErr: `invalid platform "Linux-AMD64"`,
		},
		{
			label: "component terraform version too old",
			config: &Config{
				Defaults: Defaults{Common: Common{TerraformVersion: util.Ptr("1.7.5"), Tools: lock(true)}},
				Envs: map[string]Env{
					"dev": {Components: map[string]Component{"web": {Common: version("1.3.9")}}},
				},
			},
			wantErr: "but envs/dev/web uses terraform_version 1.3.9",
		},
		{
			label: "env terraform version too old",
			config: &Config{
				Defaults: Defaults{Common: Common{TerraformVersion: util.Ptr("1.7.5"), Tools: lock(true)}},
				Envs: map[string]Env{
					"dev": {Common: version("1.2.0"), Components: map[string]Component{"web": {}}},
				},
			},
			wantErr: "but envs/dev/web uses terraform_version 1.2.0",
		},
		{
			label: "global terraform version too old",
			config: &Config{
				Defaults: Defaults{Common: Common{TerraformVersion: util.Ptr("1.3.0"), Tools: lock(true)}},
			},
			wantErr: "but global uses terraform_version 1.3.0",
		},
		{
			label: "set on tfe",
			config: &Config{
				Defaults: Defaults{Common: version("1.7.5")},
				TFE:      &TFE{Component: Component{Common: Common{Tools: lock(true)}}},
			},
			wantErr: "found in tfe",
		},
		{
			label: "tfe terraform version too old",
			config: &Config{
				Defaults: Defaults{Common: Common{TerraformVersion: util.Ptr("1.7.5"), Tools: lock(true)}},
				TFE:      &TFE{Component: Component{Common: version("1.3.0")}},
			},
			wantErr: "but tfe uses terraform_version 1.3.0",
		},
		{
			label: "tfe inherits terraform version from global",
			config: &Config{
				Defaults: Defaults{Common: Common{TerraformVersion: util.Ptr("1.7.5"), Tools: lock(true)}},
				Global:   Component{Common: version("1.4.0")},
				TFE:      &TFE{},
			},
		},
		{
			label: "account terraform version too old",
			config: &Config{
				Defaults: Defaults{Common: Common{TerraformVersion: util.Ptr("1.7.5"), Tools: lock(true)}},
				Accounts: map[string]Account{"acct": {Common: version("1.3.9")}},
			},
			wantErr: "but accounts/acct uses terraform_version 1.3.9",
		},
		{
			label: "unparseable terraform version",
			config: &Config{
				Defaults: Defaults{Common: Common{TerraformVersion: util.Ptr("1.7.5"), Tools: lock(true)}},
				Envs: map[string]Env{
					"dev": {Components: map[string]Component{"web": {Common: version("latest")}}},
				},
			},
			wantErr: `envs/dev/web has unparseable terraform_version "latest"`,
		},
		{
			label: "cdktf component terraform version too old",
			config: &Config{
				Defaults: Defaults{Common: Common{TerraformVersion: util.Ptr("1.7.5"), Tools: lock(true)}},
				Envs: map[string]Env{
					"dev": {Components: map[string]Component{"web": {Common: version("1.3.0"), Kind: &cdktf}}},
				},
			},
			wantErr: "but envs/dev/web uses terraform_version 1.3.0",
		},
		{
			label: "terraconstruct component terraform version too old",
			config: &Config{
				Defaults: Defaults{Common: Common{TerraformVersion: util.Ptr("1.7.5"), Tools: lock(true)}},
				Envs: map[string]Env{
					"dev": {Components: map[string]Component{"web": {Common: version("1.3.0"), Kind: &terraconstruct}}},
				},
			},
			wantErr: "but envs/dev/web uses terraform_version 1.3.0",
		},
		{
			label: "cdktf and terraconstruct components with recent terraform",
			config: &Config{
				Defaults: Defaults{Common: Common{TerraformVersion: util.Ptr("1.7.5"), Tools: lock(true)}},
				Envs: map[string]Env{
					"dev": {Components: map[string]Component{
						"a": {Kind: &cdktf},
						"b": {Common: version("1.4.0"), Kind: &terraconstruct},
					}},
				},
			},
		},
		{
			label: "disabled ignores old terraform in cdktf components",
			config: &Config{
				Defaults: Defaults{Common: Common{TerraformVersion: util.Ptr("1.7.5"), Tools: lock(false)}},
				Envs: map[string]Env{
					"dev": {Components: map[string]Component{"web": {Common: version("1.3.0"), Kind: &cdktf}}},
				},
			},
		},
	}

	for _, test := range cases {
		tt := test
		t.Run(tt.label, func(t *testing.T) {
			r := require.New(t)
			err := tt.config.ValidateToolsTerraformLock()
			if tt.wantErr == "" {
				r.NoError(err)
				return
			}
			r.Error(err)
			r.Contains(err.Error(), tt.wantErr)
		})
	}

	t.Run("errors are aggregated", func(t *testing.T) {
		r := require.New(t)
		config := &Config{
			Defaults: Defaults{Common: Common{TerraformVersion: util.Ptr("1.3.0"), Tools: lock(true, "bad")}},
			Global:   Component{Common: Common{Tools: lock(true)}},
		}
		err := config.ValidateToolsTerraformLock()
		r.Error(err)
		r.Contains(err.Error(), "found in global")
		r.Contains(err.Error(), `invalid platform "bad"`)
		r.Contains(err.Error(), "but global uses terraform_version 1.3.0")
	})
}

func TestIneffectiveProviderVersions(t *testing.T) {
	cdktf := ComponentKindCDKTF
	terraconstruct := ComponentKindTerraConstruct
	versioned := Common{
		Providers: &Providers{
			AWS:     &AWSProvider{CommonProvider: CommonProvider{Version: util.Ptr("~> 5.0")}},
			Datadog: &DatadogProvider{CommonProvider: CommonProvider{Version: util.Ptr("~> 3.0")}},
		},
		RequiredProviders: map[string]*GenericProvider{
			"foo": {Source: "bar/foo", CommonProvider: CommonProvider{Version: util.Ptr("1.0.0")}},
		},
	}
	unversioned := Common{Providers: &Providers{Datadog: &DatadogProvider{}}}

	c := &Config{
		Defaults: Defaults{Common: versioned},
		Envs: map[string]Env{
			"dev": {
				Common: versioned,
				Components: map[string]Component{
					"tf":                  {Common: versioned},
					"cdktf":               {Kind: &cdktf, Common: versioned},
					"cdktf-inherited":     {Kind: &cdktf},
					"construct":           {Kind: &terraconstruct, Common: versioned},
					"construct-inherited": {Kind: &terraconstruct, Common: unversioned},
				},
			},
		},
	}

	const warning = "providers.%s.version has no effect in dev/%s: the provider npm package sets the version for kind %s (see cdktf_dependencies)"
	require.Equal(t, []string{
		fmt.Sprintf(warning, "aws", "cdktf", cdktf),
		fmt.Sprintf(warning, "aws", "construct", terraconstruct),
		fmt.Sprintf(warning, "datadog", "cdktf", cdktf),
		fmt.Sprintf(warning, "datadog", "construct", terraconstruct),
	}, c.ineffectiveProviderVersions())
}
