# calendar-notes-ci

Part of Calendar Notes, with its docs in [`calendar-notes`](https://github.com/chooth13-pixel/calendar-notes) and these sibling repos:

- [`calendar-notes-web`](https://github.com/chooth13-pixel/calendar-notes-web)
- [`calendar-notes-gitops`](https://github.com/chooth13-pixel/calendar-notes-gitops)
- [`calendar-notes-infra`](https://github.com/chooth13-pixel/calendar-notes-infra)
- [`calendar-notes-platform`](https://github.com/chooth13-pixel/calendar-notes-platform)

Calendar Notes is a date-only calendar web app: each event is a note on a day, with no times. This repo holds the Go code its other repos share in their scripts and pipelines. The other repos use it at a pinned version, so a change here reaches a repo only when that repo moves to the new version.

## Contents

- [Where it lives](#where-it-lives)
- [Using it from another repo](#using-it-from-another-repo)
- [Getting started](#getting-started)
- [Checks](#checks)
- [Pipeline](#pipeline)
  - [Git hooks](#git-hooks)
- [Versions](#versions)
  - [Releasing](#releasing)
  - [Changelog](#changelog)
- [License](#license)

## Where it lives

| Path | What it holds |
|---|---|
| `toolrun/` | The one way scripts call other tools, with the real runner, and the tool path from a git config setting |
| `toolrun/toolruntest/` | The fake runner for tests: it records each call and gives set replies |
| `commitmsg/` | The commit message check: each commit in a range, or the message of a commit being made, starts with a [Conventional Commits](https://www.conventionalcommits.org/) type, such as `feat:`, or is a merge |
| `secretscan/` | The secret scan: [gitleaks](https://github.com/gitleaks/gitleaks) looks for keys, tokens and passwords in every commit in the branch's history, and hides each one it finds in its output |
| `release/` | The release steps around a pipeline's own checks: the branch check, version, changelog, move main, tag and delete branch; the branch of a system package release, and the rebase of a test branch after it; and a changelog section under any heading, for a repo whose sections aren't named `v<version>` |
| `checks/` | The checks every repo's pipeline shares: the commit messages, the secret scan, and gofmt, go vet, golangci-lint, the tests and the [govulncheck](https://go.dev/doc/security/vuln/) scan of its Go code; and for a Node repo, its own format check, lint and type check scripts, then the npm audit, where a high or critical finding stops the run unless the repo's `audit-allow.json` lists it until a date |
| `stage/` | The stage runner: it prints a header for each stage and step, and a FAILED line naming the stage and step where a run stops |
| `image/` | The image steps of a pipeline that builds an image: whether it changed since the newest version, whether its system packages or base image have updates (through [Trivy](https://trivy.dev/)), build, the registry check for the build, push, the hand-off line, calendar-notes-gitops's pin program and test pipeline, and keeping only the latest local build |
| `registry/` | Every call to the local image registry: its status for a blob or manifest, the versions and fingerprints it holds, whether a version is a given local image, the environment a version sets, removing an image or a name, and freeing its disk space |
| `scanreview/` | The scan review of a repo's images: a [Trivy](https://trivy.dev/) scan of each image it names brings its decisions file, `security/exceptions.yaml`, up to date; and the exception files written from the decisions, the allow list `.trivyignore.yaml` and the VEX statements `vex.openvex.json` |
| `internal/pipeline/` | This repo's own pipeline, which other repos can't import |
| `cmd/pipeline/` | This repo's pipeline, which the git hooks run |
| `cmd/commit-msg/` | The commit message check of a commit being made, which each repo's `commit-msg` hook runs |
| `cmd/exceptions/` | Writes, or with `--check` checks, a repo's exception files from its decisions file |
| `.githooks/` | The git hooks that start the pipeline and check each commit message |
| `TESTS.md` | How the tests are written |
| `cliff.toml` | How the changelog is grouped |

Usage examples for each package are in its `example_test.go` file.

## Using it from another repo

Add it at a version, then import its packages:

```sh
go get github.com/chooth13-pixel/calendar-notes-ci@<version>
```

Its programs in `cmd/` run at the same version, from the repo's top folder, such as from a git hook:

```sh
go run github.com/chooth13-pixel/calendar-notes-ci/cmd/commit-msg <file holding the message>
go run github.com/chooth13-pixel/calendar-notes-ci/cmd/exceptions [--check]
```

Moving to a newer version is a change like any other in that repo, checked by its own pipeline.

## Getting started

Needs [Go](https://go.dev/dl/) 1.27 or newer. `go.mod` pins the exact version, which Go fetches by itself on first use.

The pipeline also needs:

- [golangci-lint](https://golangci-lint.run/welcome/install/) 2.16
- [git-cliff](https://github.com/orhun/git-cliff/releases) 2.14 or later
- [gitleaks](https://github.com/gitleaks/gitleaks#installing) 8.30
- [govulncheck](https://go.dev/doc/security/vuln/) 1.11: `go install golang.org/x/vuln/cmd/govulncheck@v1.11.0`
- a key that git signs tags with (`user.signingkey`)

After cloning:

1. Turn on the git hooks, and make a merge on `main` always a merge commit, which they refuse: `git config core.hooksPath .githooks` and `git config branch.main.mergeoptions --no-ff`
2. If golangci-lint, git-cliff, gitleaks or govulncheck isn't on the PATH, or a git hook sees a different PATH, point this copy at it. Without a setting, the pipeline uses the tool on the PATH:
   - `git config pipeline.golangciLint <tools-dir>/golangci-lint`
   - `git config pipeline.gitCliff <tools-dir>/git-cliff`
   - `git config pipeline.gitleaks <tools-dir>/gitleaks`
   - `git config pipeline.govulncheck <tools-dir>/govulncheck`

These settings stay in `.git/config`, which is never committed. To check that the hooks are on, `git config --get core.hooksPath` should print `.githooks`.

Changes are made on `dev`, where a commit starts nothing. When a change is ready, make a `test/<name>` branch from `main`, then merge `dev` into it: that merge starts the pipeline in that terminal. A failed run keeps its branch, to look into.

## Checks

The pipeline runs these, and they can also run by hand:

```sh
gitleaks git --no-banner --redact --verbose --log-opts=HEAD .
gofmt -l .
go vet ./...
golangci-lint run ./...
go test ./...
govulncheck ./...
```

## Pipeline

`go run ./cmd/pipeline` runs the stages below in order, and a failing stage stops the run. It runs only on a `test/<name>` branch. The checks stage comes from `checks/`, and the other stages from `release/`.

```mermaid
flowchart TD
  dev["Work on dev: commits start nothing"] -- "finished work" --> start(["Commit, merge or rebase on a test/* branch"])
  start --> check{"Branch check"}
  check -- "other branch, uncommitted file, or main moved past it" --> refused(["Refused: nothing else runs"])
  check -- "ok" --> checks["Checks: commit messages, secret scan, gofmt, go vet, golangci-lint, tests"]
  checks --> version["Version: the next version from the commit messages"]
  version --> changelog["Changelog: commit the new version's section"]
  changelog --> move["Move main forward"]
  move --> tag["Tag: the signed version tag"]
  tag --> delete["Delete the test branch"]
  delete --> passed(["Passed: the folder is on main"])
  checks & version & changelog -- "fails" --> failed(["Failed: the branch is kept, main stays put"])
```

| Stage | What it does |
|---|---|
| Branch check | Stops on any branch but `test/<name>`, one with changed or untracked files that aren't committed, or one that doesn't hold `main`'s latest commit, as `main` couldn't move to it |
| Checks | The commit messages since `main`, the secret scan over every commit, then gofmt, go vet, golangci-lint and the tests |
| Version | Works out the next version from the commit messages (see [Versions](#versions)) |
| Changelog | Adds the new version's section to `CHANGELOG.md` and commits it, with the hooks off |
| Move main | Fast-forwards `main` to the branch |
| Tag | Makes the signed tag `v<version>` |
| Delete branch | Switches to `main` and deletes the test branch |

### Git hooks

Each of these calls `.githooks/start-pipeline`, which starts the pipeline on a `test/<name>` branch and waits for it:

- `post-commit`, after a commit
- `post-merge`, after a merge
- `post-rewrite`, after a rebase

A change on any other branch starts nothing. `pre-commit` and `pre-merge-commit` refuse a commit on `main`, including a merge commit, because `main` only moves when a run passes. `commit-msg` refuses a commit whose message has no type, on any branch.

## Versions

Versions follow the commit types since the last version tag, in [Conventional Commits](https://www.conventionalcommits.org/):

| Commits since the last version | Next version |
|---|---|
| A breaking change: a `!` before the colon, such as `feat!: ...`, or a `BREAKING CHANGE:` line in the body | Next major, such as 1.2.3 to 2.0.0 |
| A `feat` | Next minor, such as 1.2.3 to 1.3.0 |
| Anything else | Next patch, such as 1.2.3 to 1.2.4 |

The first version is 0.1.0.

### Releasing

A passing run makes the version tag on this machine but doesn't push it. Other repos can use the version only once its tag is on GitHub, so push it by hand:

```sh
git push origin v<version>
```

### Changelog

`CHANGELOG.md` gets a section for each version, newest first. [git-cliff](https://git-cliff.org/) builds it from the commit messages since the last version, grouped by type as `cliff.toml` sets out.

## License

MIT, see [LICENSE](LICENSE).
