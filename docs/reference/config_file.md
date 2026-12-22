---
parent: Reference
nav_order: 1
layout: default
title: Configuration file
has_toc: true
---

## Configuration file

{: .no_toc }

Fogg reads its configuration from a fogg.yml file in the root of your terraform repository.

1. TOC
{:toc}

## Example fogg.yml

```yaml
version: 2
accounts:
  logging-account:
    providers:
      aws:
        account_id: '123456789123'
        additional_regions: &id001
          - us-east-1
          - us-west-2
        role: terraform-role
  main-account:
    providers:
      aws:
        account_id: '987654321321'
        additional_regions: *id001
defaults:
  backend:
    account_id: '987654321321'
    bucket: terraform-state-bucket
    dynamodb_table: terraform-statelocks
    profile: terraform-profile
    region: us-west-2
  extra_vars:
    globalvariable: 'value'
  owner: infra-eng@mydomain.com
  project: shared-infra
  providers:
    aws:
      account_id: '987654321321'
      region: us-west-2
      version: 2.65.0
      role: terraform-role
  terraform_version: 0.12.25
  tools:
    circle_ci:
      command: lint
      enabled: true
    tflint:
      enabled: true
envs:
  development:
    components:
      webserver:
        module_source: terraform/modules/webserver
      database:
        providers:
          datadog:
            version: v2.9.0
    extra_vars:
      database_username: dev_website
  production:
    components:
      webserver:
        module_source: terraform/modules/webserver
      database:
        providers:
          datadog:
            version: v2.9.0
    extra_vars:
      database_username: prod_website
modules:
  webserver: {}
```

## Top Level Arguments

- `version` - Required, the current fogg config version is 2
- `accounts` - Specify a map of workspaces to manage in `terraform/accounts` whose state outputs are
  available to all other workspaces.
- `defaults` - Default workspace arguments that are applied to every workspace unless overridden by that workspace.
- `envs` - Create separate environments that don't share config
- `modules` - Manage [modules](https://www.terraform.io/docs/modules/index.html) in
  `terraform/modules` that can be invoked in any workspace for better code reuse.
- `mise` - Optional, manage fogg itself and `plugins.custom_plugins` with [mise](https://mise.jdx.dev),
  see [mise](#mise).

## Common workspace arguments

The following config paths all accept a standard `workspace` configuration spec:

- `accounts.{accountname}`
- `envs.{envname}.{component}`
- `defaults`

### Arguments

- `backend` - Configure the terraform remote state backend
- `extra_vars` - Any extra terraform variables to add to the workspace
- `owner` - Set the `var.owner` terraform variable to this string (email address recommended)
- `project` - Set the `var.project` terraform variable to this string
- `providers` - Preconfigure any terraform providers
- `terraform_version` - Which terraform version to use for this workspace.
- `tools` - En/Disable CI for this workspace

### `backend`

Defines terraform remote state storage for a workspace

For S3 backends:

- `account_id` - AWS Account ID
- `bucket` - Name of the S3 bucket for state storage
- `dynamodb_table` - Name of the DynamoDB table for state locks
- `profile` - AWS profile to use for authentication
- `role` - AWS role to assume for state storage
- `region` - AWS region

For Terraform Enterprise / Terraform Cloud backends

- `host_name` - Hostname of the Terraform Cloud/Enterprise instance.
- `organization` - Organization this repository belongs to.

### `providers`

Providers is a map of provider names to provider configuration values.

The currently supported providers are:

- `aws`
  - `account_id` - AWS Account ID
  - `additional_regions` - List of regions to generate provider aliases for
  - `profile` - AWS profile to use
  - `region` - Primary AWS region
  - `version` - Version of the provider to use
- `bless`
  - `aws_profile` - AWS profile to use
  - `aws_region` - AWS region to use
  - `additional_regions` - List of regions to generate provider aliases for
  - `version` - Version of the provider to use
- `datadog`
  - `version` - Version of the provider to use
- `github`
  - `organization` - GitHub Organization
  - `base_url` - URL for on-premise GitHub installations
  - `version` - Version of the provider to use
- `heroku`
  - `version` - Version of the provider to use
- `okta`
  - `org_name` - Okta organization name
  - `version` - Version of the provider to use
- `snowflake`
  - `account` - Snowflake account
  - `role` - Role to use
  - `region` - Region
  - `version` - Version of the provider to use
- `tfe` - Terraform Enterprise
  - `hostname` - Hostname for the Terraform Enterprise instance
  - `version` - Version of the provider to use

`version` has no effect on `cdktf` and `terraconstruct` components: the npm provider packages
(`@cdktn/provider-*`, see `cdktf_dependencies`) set it. fogg leaves provider versions out of their
`.fogg-component.yaml` and warns when one is set directly on such a component. For example,
`datadog: {}` is enough to enable the Datadog provider.

### `tools`

Define CI integrations.

The currently supported CI tools are:

- `travis_ci`
  - `aws_iam_role_name` - Configure the CI toole to assume this role before running checks
  - `test_buckets` - Whether to run checks
  - `command` - Which makefile target to use to validate the workspace (default is "check")
  - `enabled` - boolean, enable this CI tool
- `circle_ci`
  - `aws_iam_role_name` -
  - `test_buckets` -
  - `command` -
  - `ssh_key_fingerprints` -
  - `enabled` - boolean, enable this CI tool
- `github_actions_ci`
  - `aws_iam_role_name` -
  - `test_buckets` -
  - `command` -
  - `enabled` - boolean, enable this CI tool
  - `ssh_key_secrets` - list of strings, github actions secrets containing ssh keys for pulling code from private repos
- `tflint`
  - `enabled` - boolean, enable this CI tool
- `terraform_lock` - repo-level, only valid under `defaults.tools` (setting it on an account, env,
  component, `global` or `tfe` is a validation error)
  - `enabled` - boolean, default `false`. Commit `.terraform.lock.hcl` files for all components
    (terraform, `cdktf` and `terraconstruct`): the repo root `.gitignore` stops ignoring them, every
    component gets a [`make lock`](make_targets/lock.md) target, `make init` (terraform components)
    and `make check-plan` (`cdktf` and `terraconstruct` components) run
    `terraform init -lockfile=readonly` (and fail with a hint to run `make lock` when the lock file is
    missing or out of date) and, with Atlantis enabled, `.terraform.lock.hcl` is added to each
    project's `autoplan.when_modified`. Requires `terraform_version` >= 1.4.0 for every component.
  - `platforms` - list of `<os>_<arch>` strings to record provider checksums for in `make lock`,
    default `[linux_amd64, linux_arm64, darwin_arm64]`. Include every platform terraform runs on
    (CI, Atlantis, developer machines); on other platforms `make init` warns and skips the plugin cache.
    When [`mise.enabled`](#mise) is set, the same platforms are also the ones `make mise-lock` locks
  - `fs_mirror` - optional filesystem mirror, passed to `make lock` as
    `terraform providers lock -fs-mirror=<path>` so provider packages are read from a local
    directory instead of being downloaded for every platform. An absolute path, a path relative to
    the repo root, or a path starting with `~/` (rendered as `$(HOME)/...`). The mirror must contain
    the packages for every listed platform. It is exported to make as `TERRAFORM_LOCK_FS_MIRROR`

  ```yaml
  defaults:
    tools:
      terraform_lock:
        enabled: true
        platforms: [linux_amd64, linux_arm64, darwin_arm64]
  ```

  Why: a validly signed but malicious provider release can only be kept out of a repo by pinning
  the exact provider packages it uses. Without a committed lock file, `terraform init` picks the
  newest version matching the constraints and Atlantis runs `init -upgrade` whenever no
  `.terraform.lock.hcl` is tracked in git, so a new (possibly compromised) release is adopted
  silently. With the lock file committed, versions and checksums only change through an
  explicit, reviewable `make lock`. `terraform providers lock` records `h1:` checksums for every
  listed platform, so CI and Atlantis on linux and developers on macOS can all verify the same
  packages; since terraform 1.4 the plugin cache (`TF_PLUGIN_CACHE_DIR`, which fogg sets) is only
  used for packages whose checksum for the current platform is in the lock file.

  `cdktf` and `terraconstruct` components: their provider versions come from the synthesized
  `cdk.tf.json`, which follows the npm provider packages (`@cdktn/provider-*`), so `pnpm-lock.yaml`
  and `.terraform.lock.hcl` together pin them: `make lock` synthesizes first, then locks what the
  synthesized configuration requires. Each of these components has its own create-once
  `.gitignore`, which takes precedence over the repo root one and, when fogg created it,
  ignores `.terraform.lock.hcl`. While `terraform_lock` is enabled, `fogg apply` removes lines that
  are exactly `.terraform.lock.hcl` from those files (other lines, including your own, are kept)
  and logs each file it changes. Turning `terraform_lock` off again does not add the line back:
  delete the committed lock files or re-add the line yourself if you want them ignored again.

## mise

[mise](https://mise.jdx.dev) can install fogg itself and the tools you declare in
`plugins.custom_plugins`, replacing the download done by `fogg setup`. It is opt in and repo-level:

```yaml
mise:
  enabled: true
```

- `enabled` - boolean, default `false`. When `true`, `fogg apply` generates
  `.config/mise/conf.d/fogg.toml`. When `false` (or the section is removed), a previously generated
  file is deleted, but only if it still carries the fogg "Auto-generated" header.

What changes when it is enabled:

- **Generated files.** `.config/mise/conf.d/fogg.toml` is owned by fogg and holds the fogg self-pin
  (`github:vincenthsh/fogg`, at the version running `fogg apply`) and one entry per custom plugin.
  Files in `conf.d` have the lowest precedence, so an entry in your own `mise.toml` with the same
  tool key (for example `github:getsops/sops`) overrides fogg's entry; fogg never touches your
  `mise.toml`. A different key for the same binary (the `sops` short name resolves to
  `aqua:getsops/sops`) is a second tool, not an override: remove the plugin from `fogg.yml`
  instead. Two custom plugins from the same GitHub repo map to the same mise tool and are rejected. `.config/mise/mise.lock` is created by you, see
  below, and committed.
- **Platforms.** The mise platforms come from `defaults.tools.terraform_lock.platforms` (default
  `linux_amd64`, `linux_arm64`, `darwin_arm64`), mapped to `linux-x64`, `linux-arm64`,
  `macos-x64`, `macos-arm64` and `windows-x64`. Any other terraform platform is a validation error.
  The fogg self-pin only covers darwin and linux (fogg has no windows release assets).
- **`make setup`** checks that `mise` is on `PATH`, runs `mise install` (with `--locked` when
  `.config/mise/mise.lock` exists), then verifies each fogg-owned tool with `mise where`. It still
  runs `fogg setup` for `plugins.terraform_providers`, which mise does not manage.
- **`make mise-lock`** runs `mise lock --platform <platforms>` to write `.config/mise/mise.lock`
  with URLs and checksums for every platform. Run it after changing tools and commit the result.
  mise only reads config files it trusts: in a fresh checkout run `mise trust` (or set
  `MISE_TRUSTED_CONFIG_PATHS`) first.
- **CI.** The GitHub Actions workflow uses `jdx/mise-action` before `make setup`; the CircleCI
  config installs mise with `curl https://mise.run | sh`. In both, `fogg apply` and `fogg fmt` are
  run through the mise-installed fogg instead of `.fogg/bin/fogg`.

Backend mapping of each custom plugin:

| custom plugin url | mise tool |
| --- | --- |
| `https://github.com/<owner>/<repo>/releases/download/<tag>/<asset>` with the same owner, repo and tag on every platform | `github:<owner>/<repo>`, `version` from the tag (`v` prefix dropped, other prefixes become `version_prefix`), one `asset_pattern` per platform |
| anything else (other hosts, tags that differ per platform, tags without a version) | `http:<name>`, `version` is the first `x.y.z` in the url, one `url` per platform |

`format: bin` plugins get `bin = "<name>"`; `tar`/`zip` plugins keep `strip_components`. Plugins
whose version cannot be derived or whose format is unknown are skipped with a warning (pin them in
your `mise.toml`). `os_map` and `arch_map` are applied when rendering the urls. The fogg self-pin is
skipped, with a warning, for dev builds (`undefined-pre+undefined.dirty`, `-pre`, `.dirty`): they
have no release to download.

Warnings: `fogg apply` logs every mapping caveat and writes it as a `# WARNING:` comment above the
tool in `fogg.toml`. They flag a url that does not vary with `{{.OS}}` or `{{.Arch}}` (or hardcodes
one), os or arch values missing from `os_map`/`arch_map`, and multi-host or multi-tag urls that fall
back to the http backend. The github backend matches `asset_pattern` exactly and case
sensitively, so a flagged tool usually fails `mise lock`. For example conftest publishes
`conftest_0.55.0_Linux_x86_64.tar.gz` and `conftest_0.55.0_Darwin_arm64.tar.gz`, so a plugin url
with a hardcoded `x86_64` and lowercase `{{.OS}}` produces `..._darwin_x86_64.tar.gz` for macOS arm64
and `mise lock` fails with "No matching asset found". Fix it with `{{.OS}}`/`{{.Arch}}` in the url plus
`os_map`/`arch_map` (for example `linux: Linux`, `amd64: x86_64`), or pin the tool in your `mise.toml`.

## envs

Fogg manages workspaces within environments (think "dev", "staging" and "prod" for example) that
don't share state between them.

Each workspace within an environment is called a `component`

### env arguments

- `components` - This is a map of workspace names to [workspace configurations](#common-workspace-arguments)

### component arguments

In addition to the common workspace arguments, components also support the following arguments:

- `eks` - Object that contains a `cluster_name` key to point terraform to a kubectl context
- `kind` - String,  only `terraform` is supported (DEPRECATED)
- `module_source` - String, path to a terraform module to use for this component. If this is a
  relative path such as `terraform/modules/webserver`, fogg will generate a main.tf in this
  component with a full invocation to this module.
- `module_name` - If module_source is supplied, this is the name to use for the module invocation resource.
