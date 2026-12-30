# joy

Last verified: 2026-12-29

Joy is the `joy` CLI. It promotes project releases across environments. Its state lives in a separate catalog repository of Kubernetes-style YAML files for environments, projects and releases. The CLI reads that catalog, edits it and opens promotion pull requests against it. It does not deploy. ArgoCD detects the catalog changes and deploys them, and that code is not in this repository.

The CLI is the Go module at the repository root. `cmd/joy/` is its entry point.

## Before you write Go

Before you write or change Go, read the Go conventions for each topic your change touches, such as errors, tests or configuration. This file adds only what joy does differently. The conventions live in the `nestoca/ai-tooling` repository on GitHub.

## Map

| Path | Owns |
|---|---|
| `cmd/joy/` | The `joy` commands, grouped into files by command group. Tests sit beside the files that have them. `testdata/` holds their golden inputs. |
| `cmd/lock-migrator/`, `cmd/tag-migrator/` | Two separate programs that rewrite catalog YAML. The `joy` binary does not build them in. |
| `internal/` | Packages the CLI uses, which only code under the `github.com/nestoca/joy` import path can import: `release` (render, promote, validate), `pr`, `git`, `k8s` (clusters), `secret` (sealed secrets), `preview`, `yml` (YAML edits), `patch` (RFC 6902 patches) and `config`. |
| `pkg/` | Packages other modules can import, such as `pkg/catalog`, which reads the catalog, and `pkg/helm`. |

Some files are generated. The mocks named `*_mock.go` come from the `//go:generate moq` lines in the interface files. Regenerate them from the repository root with `go generate ./...`, and do not edit them by hand. `make setup` installs `moq`.

## Seams

- **Catalog.** Many commands and internal packages import `pkg/catalog`, so a change to its types reaches all of them.
- **Pull requests.** `internal/git/pr` defines the pull request provider that the CLI uses to open pull requests.
- **Catalog tests in CI.** A pull request dispatches the `joy-test` workflow in the catalog repository and waits for it, unless it changes only `CHANGELOG.md`. A change can fail there even when every test here passes.
- **Releases.** A push to master that changes anything besides `CHANGELOG.md` writes `CHANGELOG.md` from the commit subjects and publishes the binary with GoReleaser.

## Gotchas

- `CHANGELOG.md` is written by the release job. Do not edit it by hand.
- Commit subjects are conventional commits, such as `feat(PLT-1234): ...`. The release job reads them to write the changelog.
- `make test` runs `go vet` and then the tests one package at a time (`-p 1`).
- The clone helper in `internal/testutils` authenticates with `GH_TOKEN`. `TestReleaseRender` runs `git clone` on `CATALOG_TEST_REPO` directly and does not read `GH_TOKEN`, so set `CATALOG_TEST_REPO` to a URL Git can authenticate, through a credential helper, or use SSH for its default URL.
- Command output is what developers read in their terminals. Changing a flag, a message or a file the CLI writes changes what every user sees.

## Where to look

| Your task | Or the failure | Read |
|---|---|---|
| Add or change a command | A command's output differs from its golden file in `cmd/joy/testdata/` | The Go conventions for testing |
| Change how YAML is read or written | A catalog file changes its layout, its comments or its indent after a write | `internal/yml/` and its tests |
| Change how the catalog is read | A release or project is missing from a listing | `pkg/catalog/` |
| Change an interface | A mock "does not implement" it, or a mock is stale | The Go conventions for code generation |
| Change the cluster commands | A cluster command fails against a real cluster | `internal/k8s/` |
| Run the tests | A test clones the catalog and fails on authentication | The gotchas above |
| Commit or open a pull request | CI fails in the catalog's `joy-test` workflow | The Go conventions for verifying a change |
| Add an environment variable | The CLI behaves differently in one environment | The Go conventions for configuration |

## Keeping this file true

Change the code these files describe, and update the file in the same pull request. Follow the guidelines for editing agent instruction files when you change this file.
