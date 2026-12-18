# Development

## Environment

Open this repository in Visual Studio Code and select "Reopen in Container". The devcontainer
installs Go tooling, Docker and the GitHub CLI, then runs `make setup`.
The committed feature lockfile makes the feature resolution reproducible.
Runtime and tool versions live in [devcontainer.json](../../.devcontainer/devcontainer.json).

For a host setup, install Docker and the same language tools, then run `make setup`.
Use the Go toolchain from [go.mod](../../go.mod) and the devcontainer's golangci-lint version.
The `go` directive sets the minimum version. The `toolchain` directive selects
the compiler for CI and packaging. Keep the devcontainer and Docker builder aligned with it.

## Commands

| Command         | Purpose                                           |
| --------------- | ------------------------------------------------- |
| `make setup`    | Install or verify dependencies                    |
| `make lint`     | Check application code and repository files       |
| `make lint-fix` | Apply supported formatting fixes                  |
| `make test`     | Run tests and collect coverage                    |
| `make audit`    | Check production dependencies for vulnerabilities |
| `make build`    | Build locally without publishing                  |
| `make ci`       | Run the complete local validation sequence        |

After `make build`, run `./bin/next-ip --help` for examples and
`./bin/next-ip --version` to check the build. Go embeds the module version
for tagged builds and versioned installs. Builds without version information
print `next-ip (devel)`.

`make lint-repository` uses the same pinned Hoverkraft Super-Linter image and
tool configuration as CI, without a repository validator allowlist. It checks
workflows, action pinning policy, configuration,
Markdown, spelling, shell scripts, Dockerfiles and infrastructure security.
Language lint runs through the project-owned tools in `make lint-code` and the shared
language CI, so dependency resolution and tool configuration stay consistent.
The shared Super-Linter image detects the root `go.mod` and checks all packages
together with `GO_MODULES`. Local and hosted linting use the same defaults.

## Continuous integration

Pull requests, merge queues and main-branch pushes run the shared language checks
and repository linter. The weekly release workflow runs these checks even when
there is nothing to publish, so newly disclosed vulnerabilities are still detected.
Common's linter runs CodeQL for GitHub Actions. Go CI runs CodeQL for Go,
lint, tests, coverage, audit and build with the release toolchain. Add checks in
[`__checks.yml`](../../.github/workflows/__checks.yml). The shared workflow publishes
one report even on failure. The separate `CI complete`
job requires the checks and the report to succeed. The semantic PR workflow and repository linter
share [.commitlintrc.json](../../.commitlintrc.json).

External actions and reusable workflows use reviewed release SHAs with matching
version comments. Dependabot maintains these references.

Dependabot is the primary updater for Go modules, GitHub Actions, Docker images
and devcontainer features, with weekly groups and a seven-day cooldown.
Renovate is limited to versions outside those supported manifests: Go and
golangci-lint feature options, and the govulncheck version embedded in the Makefile.
Renovate's Go module manager is disabled; Dependabot owns `go.mod`.
The scheduled [Renovate workflow](../../.github/workflows/__renovate.yml) uses
`CI_BOT_APP_CLIENT_ID` and `CI_BOT_APP_PRIVATE_KEY`; its
[configuration](../../.github/renovate.json) explicitly limits enabled managers.
Review the lockfile and run `make ci` when updating dependencies or features.

## Release executables

The [Go CI job](../../.github/workflows/__checks.yml) detects `./cmd/next-ip`
and uses the shared `binary` preset for snapshots and releases. It produces
standalone executables for Linux and macOS (amd64 and arm64) and Windows
(amd64), plus `checksums.txt`. The [release workflow](../../.github/workflows/release.yml)
shares the tag format and download links between preparation and publication.

The shared `prepare-package-release.yml` plans a `v`-prefixed tag and handles
no-change runs, already-published releases and manual tag recovery. Runs with
status `ready` pass the planned tag to Go CI for packaging. The shared Go
`release.yml` workflow publishes the executables and checksums only after all checks, including
repository lint and reporting, pass.
Publication verifies the artifact belongs to the same run, commit and planned tag,
then attaches it without rebuilding. `CHANGELOG_SUMMARY` contains the optional
complete summary configuration; no provider-specific key is assembled in this repository.

To reproduce the snapshot locally, check out the pinned `ci-github-go` revision
beside this repository. Use the GoReleaser version in its `actions/package/action.yml`.

```sh
GO_MAIN=./cmd/next-ip goreleaser release --clean --skip=publish --snapshot \
  --config ../ci-github-go/actions/package/presets/binary.yml
cat dist/checksums.txt
```

GoReleaser builds each executable in a platform directory under `dist/`.
Go CI stages the files under the names listed in `checksums.txt`. When upgrading
Go CI, compare those names with the release links. To verify the complete
set on Linux, run `sha256sum --check checksums.txt` inside the extracted CI artifact.

## Build from source

Run `make build` and then `./bin/next-ip 192.0.2.12/24`. To run without
keeping a binary, use `go run ./cmd/next-ip 192.0.2.12/24`.

To try the local container image, run these commands from the repository root.

```sh
docker build -t next-ip .
docker run --rm next-ip 192.0.2.12/24
```

The container runs as a non-root user and declares `HEALTHCHECK NONE`. This
one-shot CLI exits after printing its result and has no health endpoint.
