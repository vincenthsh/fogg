---
parent: Make Targets
grand_parent: Reference
layout: default
title: lock
---

Updates the component's `.terraform.lock.hcl` with `terraform providers lock`, recording provider
checksums for every platform in `defaults.tools.terraform_lock.platforms`. Available when
[`tools.terraform_lock`](../config_file.md#tools) is enabled; otherwise it prints that the feature
is not enabled and exits successfully.

`make lock` only needs access to the provider and module registries. It runs
`terraform init -backend=false` to install the component's modules (which
`terraform providers lock` needs to see their provider requirements) and to bring the lock file in
line with the configuration, then `terraform providers lock`. Neither command initializes the
backend or uses cloud credentials, so it works in a component that has never been initialized.

Provider versions that are already locked are kept. Providers that are newly required are added,
providers that are no longer required (for example after a provider is disabled in `fogg.yml`) are
removed, and checksums for new platforms are added. If a version constraint changed so that a
locked version no longer matches, `make lock` fails; re-run with `TERRAFORM_LOCK_UPGRADE=1` to set
the lock file aside first, which selects the newest version allowed by the constraints for
**every** provider in the component. If that run fails, the previous lock file is restored. Review
the diff before committing. Checksums for platforms removed from `platforms` are not deleted.

`terraform providers lock` does not use the plugin cache: every run downloads each provider
package for every listed platform, even when nothing changes, so `make lock` at the repo root can
take several minutes in repos with many components or large providers.

With `terraform_lock` enabled, `make init` (and therefore `plan`, `apply` and `check-plan`) runs
`terraform init -lockfile=readonly`: it never changes the lock file and fails, pointing to
`make lock`, when the lock file is missing or does not cover the configured providers. When terraform
itself suggests running `terraform init` without `-lockfile=readonly`, run `make lock` instead.

On a platform that is not in `platforms` (for example `darwin_amd64` or `windows_amd64` with the
default list), `make init` succeeds with a "Provider lock file not updated" warning and downloads
providers instead of using the plugin cache, because terraform only reuses cached packages whose
checksum for the current platform is in the lock file. Add the platform to `platforms` and run
`make lock` to fix that.

## Usage

In a component:

```shell
make lock
make lock TERRAFORM_LOCK_UPGRADE=1
```

In an env directory, `make lock` runs it in every terraform component of the env. At the repo root,
`make lock` runs it in all accounts, envs and `global` (`lock-accounts`, `lock-envs` and
`lock-global` run one group).
