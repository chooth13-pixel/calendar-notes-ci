package pipeline

import (
	"slices"
	"testing"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun/toolruntest"
)

// GIVEN the current branch is "test/one"
// AND every file is committed
// AND the newest version tag is v0.2.0
// AND the one commit since v0.2.0 is "feat: add the secret scan"
// AND the pinned Go toolchain lives in "/go-root"
// AND gitleaks, golangci-lint and git-cliff come from the PATH
// WHEN the pipeline runs
// THEN it passes
// AND it runs the branch check, checks, version, changelog, move main, tag and delete branch stages in that order
// AND its branch check checks the branch, that every file is committed, and that the branch holds main's latest commit
// AND its checks stage checks the commit messages since main, then runs the secret scan, gofmt, go vet, golangci-lint and the tests
// AND it adds the changelog section for v0.3.0, with the commits since v0.2.0, and commits it as "docs: changelog for 0.3.0", with the git hooks off
// AND it fast-forwards main to the branch
// AND it makes the signed tag v0.3.0
// AND it switches to main and deletes "test/one"
func TestRunRunsStagesInOrder(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	fake.Reply("git branch --show-current", toolruntest.Reply{Output: "test/one"})
	fake.Reply("go env GOROOT", toolruntest.Reply{Output: "/go-root"})
	fake.Reply("git config --type=path --get pipeline.gitleaks", toolruntest.Reply{ExitCode: 1})
	fake.Reply("git config --type=path --get pipeline.golangciLint", toolruntest.Reply{ExitCode: 1})
	fake.Reply("git config --type=path --get pipeline.gitCliff", toolruntest.Reply{ExitCode: 1})
	fake.Reply("git tag --list v* --sort=-v:refname", toolruntest.Reply{Output: "v0.2.0"})
	fake.Reply("git log --format=%s v0.2.0..HEAD", toolruntest.Reply{Output: "feat: add the secret scan"})

	// Act
	err := Run(fake)

	// Assert
	if err != nil {
		t.Fatalf("Run() = %v; want nil", err)
	}
	branchCheck := []string{
		"git branch --show-current",
		"git status --porcelain",
		"git merge-base --is-ancestor main HEAD",
	}
	checks := []string{
		"git log --format=%h %s main..HEAD",
		"gitleaks git --no-banner --redact --verbose --log-opts=HEAD .",
		"/go-root/bin/gofmt -l .",
		"go vet ./...",
		"golangci-lint run ./...",
		"go test ./...",
	}
	version := []string{
		"git tag --list v* --sort=-v:refname",
	}
	changelog := []string{
		"git-cliff --config cliff.toml --unreleased --tag v0.3.0 --prepend CHANGELOG.md v0.2.0..HEAD",
		"git add CHANGELOG.md",
		"git -c core.hooksPath=/dev/null commit --quiet -m docs: changelog for 0.3.0",
	}
	moveMain := []string{
		"git fetch --quiet . HEAD:main",
	}
	tag := []string{
		"git tag -s v0.3.0 -m Version 0.3.0",
	}
	deleteBranch := []string{
		"git switch --quiet main",
		"git branch --quiet -d test/one",
	}
	want := slices.Concat(branchCheck, checks, version, changelog, moveMain, tag, deleteBranch)
	calls := slices.DeleteFunc(slices.Clone(fake.Calls()), func(call string) bool {
		return !slices.Contains(want, call)
	})
	if !slices.Equal(calls, want) {
		t.Errorf("Calls() = %q; want %q in that order", fake.Calls(), want)
	}
}
