# Development

Use [mise](https://mise.jdx.dev/) **2026.9.18+** to select the locked tools.

```shell
mise trust
mise install
mise run check:full
```

## Common tasks

| Command | Purpose |
| --- | --- |
| `mise run format` | Format Go code and tidy modules |
| `mise run tidy` | Tidy the root, benchmark, and all example modules |
| `mise run tidy:check` | Check all module files without changing them |
| `mise run lint` | Check Go, modules, and workflows |
| `mise run test` | Test Go code and examples |
| `mise run test:go --race` | Go tests with race detection |
| `mise run test --coverage` | Go and example coverage |
| `mise run test:matrix` | Minimum and stable Go versions |
| `mise run test:go:darwin-arm64` | Cross-build the root module for Darwin ARM64 |
| `mise run test:module` | Test the distributable module archive without nested modules or Git metadata |
| `mise run test:shells` | Mandatory interactive Bash/Fish/Nushell/PowerShell/Zsh E2E tests in Linux containers |
| `mise run test:fuzz` | Bounded parser fuzzing |
| `mise run test:benchmarks` | Check comparison adapters and their module |
| `mise run bench` | Measure CLI lifecycle comparisons and update the results page |
| `mise run check:full` | Full quality gate |
| `mise run tools:update` | Refresh locked tool versions |

List all tasks with `mise tasks`. Race detection needs a C toolchain:
GCC on Linux, Xcode Command Line Tools on macOS, or MinGW-w64 on Windows.

## Shell E2E tests

`check:full` includes a mandatory container suite. Install Podman (recommended:
rootless) or Docker; the runner prefers Podman when both are present. On macOS or
Windows, start the runtime's Linux VM first.

```shell
mise run test:shells
mise run test:shells --engine podman
mise run test:shells --engine docker
mise run test:shells --coverage
```

The runner cross-builds static Linux fixture binaries with the project's Go
toolchain. Its temporary build context contains only those binaries and the test
assets, not the repository, Git metadata, or local configuration. No bind mounts,
daemon socket mounts, privileged containers, or host shell installations are needed.
The test containers have no network access; image building needs registry/package
access. Containers and temporary files are cleaned up; image layers remain cached.

The Containerfiles pin Bash **5.2.37**, Nushell **0.114.1**, and PowerShell **7.5.0**
images by manifest digest, Fish **4.0.2** through Alpine package `fish=4.0.2-r0`,
and Zsh **5.9** through `zsh=5.9-r5`.
PowerShell runs separately on Ubuntu (amd64) or Azure
Linux (arm64), keeping its native .NET environment. The runner cross-compiles a Go
test binary with the `shell_e2e` build tag.
Its Go PTY driver uses Linux terminal ioctls from the existing `golang.org/x/sys`
dependency and embedded shell setup scripts. It installs adapters through the
real CLI command, starts interactive Bash/Readline, Fish, Nu/Reedline, PowerShell/PSReadLine, and Zsh/ZLE,
presses Tab, and reads the line-editor buffer. It verifies on-demand Bash loading,
Fish/Nu/Zsh autoload, PowerShell profile loading/preservation, quotes, Unicode, paths, context-dependent values, real `compopt`
NoSpace/KeepOrder behavior, cursor edits, and binary replacement without adapter
reinstallation. Initialization markers prove that requests bypass normal startup.
PowerShell tests also execute completed arguments in both Standard and Legacy
native argument modes, with ASCII pipeline encoding. The adapter targets 5.1+;
Windows PowerShell 5.1 itself is not part of this Linux E2E suite.
Zsh tests cover native menus/KeepOrder, NoSpace, mid-word and Unicode cursor edits,
directory-only completion, preserved startup content/styles, existing compinit,
non-exported custom ZDOTDIR settings, and sourcing the generated autoload file.
Fish tests cover descriptions/order in the native completion API and actual pager,
empty/multiline values, escapes, non-evaluated substitutions, native suffix matching,
directory-only paths, command decorators, preserved config, and binary replacement.
Missing/wrong-version shells and missing runtimes are errors, never skips.

`--coverage` measures host-side orchestration in `profile.shell-runner.cov`,
instruments the actual fixture binaries, collects their Go runtime
coverage from both stopped containers using the engine's copy command, and merges
it into `profile.shells.cov` with Go's `covdata` tooling. CI includes this artifact
in the same Coveralls upload as the Go matrix and example profiles, so native
shell execution contributes to the reported library coverage.

Before upload, `internal/coveragemerge` unions the Go, example and shell profiles
into `profile.merged.cov`. A block hit in any run remains covered; independent
zero-hit reports cannot clear it. Output uses Go's set mode and canonical module
paths, including nested example files, so Coveralls receives each source once.

The lighter `TestNativeShellCompletion` Go test still uses locally available
shells and can skip unavailable ones. The separate container suite is the required
CI guarantee and also runs in the dependency-update quality gate.

## Examples and coverage

Examples are independent modules under [`_examples`](../_examples).

```shell
mise example simple Ada
mise run test:examples:code
mise run test:examples:examples
mise run test:go --coverage -- -run TestTaggedCalendarDefaultsEnvironmentAndCLI
```

Plain `go test ./...` does not build example modules. Example tasks use
`-count=1` to include changes in those modules.

Module-archive checks build a Go module zip from repository sources and run its
tests after extraction. Example-list tests use their own fixtures; mise task
integration requires a Git checkout. Explicit example checks still require the
complete repository.

- Go coverage: `profile.cov`.
- Example-binary coverage: `profile.examples.cov`, including library calls.
- Shell-fixture coverage: `profile.shells.cov`, including the real adapter queries and installation paths.
- Shell-runner coverage: `profile.shell-runner.cov`, including real container orchestration.
- Combined CI coverage: `profile.merged.cov`, the union uploaded to Coveralls.
- `CLI4G_CI=1` enables race/verbose/coverage for Go tests and binary coverage
  for examples; Go tests then write `profile.cov.full`.

## Go dependency updates

The root, `_benchmarks`, and every directory under `_examples` are independent
Go modules. Nested modules use a local `replace` for cli4g, so an update to the
root's dependencies can also require changes to their `go.mod` or `go.sum` files.
Dependabot grouping does not guarantee those transitive checksum updates.

After updating dependencies, including on a Dependabot PR, run:

```shell
mise run tidy
mise run tidy:check
mise run check:full
```

`tidy` processes the root first, then the benchmark and example modules, with
`GOWORK=off` and the locked Go toolchain. Commit all resulting module-file changes
with the dependency update. Do not edit `go.sum` by hand or remove older versions
just because a newer version is selected: their `go.mod` checksums can still be
needed to resolve the module graph.

The standard local `check` includes the same all-module check through `lint`.
CI runs it before the expensive quality checks and fails with the module's name
and the required diff. It does not silently repair or commit changes.

## CI

- Go linting: Linux, macOS Intel, Windows.
- Runtime tests: Go 1.26.0 only on `ubuntu-latest`; Go 1.27.0 and stable Go on each OS, including example binaries; macOS uses `macos-26-intel`.
- Darwin ARM64: an additional cross-build in both macOS Go-version jobs; native ARM64 execution is outside this matrix.
- Shell E2E: a required Linux job using rootless Podman and pinned Bash/Fish/Nushell/PowerShell/Zsh versions.
- Shared checks: once on Linux; formats, module archives, workflows, example code,
  benchmark-adapter correctness, fuzzing, and vulnerabilities. Timing measurements
  are run separately on an idle machine, not in CI.
- Coverage: one Coveralls upload containing every matrix profile.
- CodeQL: separate manual-build analysis.

New runs automatically cancel superseded runs of the same pull request. Go
package builds use `GOFLAGS=-p=2`; Go processes use `GOMAXPROCS=4`, or `2` on macOS.
This bounds simultaneous compiler and analysis work on the hosted runners.
macOS lint additionally uses Go's soft heap budget `GOMEMLIMIT=4GiB`.

Tool requests are in `mise.toml`; lockfiles select exact versions and checksums.
The weekly dependency workflow opens a PR without running tests itself. It
accepts Go toolchain releases after one day and other tool releases after seven
days. The Go versions pinned for compatibility tests are unchanged.
The regular PR CI validates the updates, including the vulnerability scan.
The workflow uses a GitHub App installation token to sign commits and create
or update PRs as the same bot, so GitHub starts PR CI without manual approval.
The PR description lists the version changes in the lockfiles.

The workflow runs only from `main`, including when started manually. Only the
PR creation job uses the `mise-dependency-updates` environment; it does not
create a GitHub deployment.

Before enabling the workflow:

1. Install a dedicated GitHub App on this repository only, with **Contents**
   and **Pull requests** set to **Read and write**.
2. In **Settings → Environments**, create `mise-dependency-updates`. Under
   **Deployment branches and tags**, choose **Selected branches and tags**
   and add only a branch rule for `main`. Leave required reviewers off so
   scheduled runs do not wait for approval.
3. In that environment, set `MISE_UPDATE_APP_CLIENT_ID` as an environment
   variable and `MISE_UPDATE_APP_PRIVATE_KEY` as an environment secret.
   Do not store the private key as a repository or organization secret.
