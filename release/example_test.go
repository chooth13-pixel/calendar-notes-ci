package release_test

import (
	"fmt"
	"os"

	"github.com/chooth13-pixel/calendar-notes-ci/release"
	"github.com/chooth13-pixel/calendar-notes-ci/toolrun/toolruntest"
)

func Example() {
	runner := toolruntest.New()
	runner.Reply("git branch --show-current", toolruntest.Reply{Output: "test/one"})
	runner.Reply("git config --type=path --get pipeline.gitCliff", toolruntest.Reply{ExitCode: 1})

	branch, _ := release.CheckBranch(runner)
	newestVersion, nextVersion, _ := release.NextVersion(runner)
	_ = release.AddChangelog(runner, newestVersion, nextVersion)
	_ = release.MoveMain(runner)
	_ = release.Tag(runner, nextVersion)
	_ = release.DeleteBranch(runner, branch)

	for _, call := range runner.Calls() {
		fmt.Println(call)
	}
	// Output:
	// git branch --show-current
	// git status --porcelain
	// git merge-base --is-ancestor main HEAD
	// git tag --list v* --sort=-v:refname
	// git config --type=path --get pipeline.gitCliff
	// git-cliff --config cliff.toml --unreleased --tag v0.1.0 --prepend CHANGELOG.md
	// git add CHANGELOG.md
	// git -c core.hooksPath=/dev/null commit --quiet -m docs: changelog for 0.1.0
	// git fetch --quiet . HEAD:main
	// git tag -s v0.1.0 -m Version 0.1.0
	// git switch --quiet main
	// git branch --quiet -d test/one
}

func ExampleNextVersion() {
	runner := toolruntest.New()
	runner.Reply("git tag --list v* --sort=-v:refname", toolruntest.Reply{Output: "v1.2.3\nv1.2.2"})
	runner.Reply("git log --format=%s v1.2.3..HEAD", toolruntest.Reply{Output: "fix: trim the output\nfeat: add the changelog"})

	newestVersion, nextVersion, err := release.NextVersion(runner)

	fmt.Println(newestVersion, nextVersion, err)
	// Output: v1.2.3 1.3.0 <nil>
}

func ExampleAddChangelogSection() {
	repo, _ := os.MkdirTemp("", "repo")
	defer func() { _ = os.RemoveAll(repo) }()
	start, _ := os.Getwd()
	_ = os.Chdir(repo)
	defer func() { _ = os.Chdir(start) }()
	_ = os.WriteFile("CHANGELOG.md", []byte("# Changelog\n"), 0o644)
	runner := toolruntest.New()

	err := release.AddChangelogSection(runner, "web 2.2.0 (2027-01-02)", "web 2.2.0")

	fmt.Println(err)
	// Output:
	// CHANGELOG.md has a new section: web 2.2.0 (2027-01-02).
	// <nil>
}

func ExampleStartPackageUpdates() {
	runner := toolruntest.New()

	packageBranch, _ := release.StartPackageUpdates(runner)
	_ = release.MoveMain(runner)
	_ = release.DeleteBranch(runner, packageBranch)
	_ = release.RebaseOnMain(runner, "test/one")

	for _, call := range runner.Calls() {
		fmt.Println(call)
	}
	// Output:
	// git log --format=%s main..test/package-updates
	// git switch --quiet -C test/package-updates main
	// git -c core.hooksPath=/dev/null commit --quiet --allow-empty -m fix(security): update the system packages
	// git fetch --quiet . HEAD:main
	// git switch --quiet main
	// git branch --quiet -d test/package-updates
	// git switch --quiet test/one
	// git -c core.hooksPath=/dev/null rebase --quiet main
}
