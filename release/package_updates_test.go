package release

import (
	"slices"
	"testing"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun/toolruntest"
)

// WHEN a package release starts
// THEN it is on "test/package-updates", a test branch made from main
// AND the branch's only commit is an empty fix(security) one, made with the git hooks off
func TestStartPackageUpdatesCommitsOnABranchFromMain(t *testing.T) {
	// Arrange
	fake := toolruntest.New()

	// Act
	branch, err := StartPackageUpdates(fake)

	// Assert
	want := []string{
		"git log --format=%s main..test/package-updates",
		"git switch --quiet -C test/package-updates main",
		"git -c core.hooksPath=/dev/null commit --quiet --allow-empty -m fix(security): update the system packages",
	}
	if branch != "test/package-updates" || err != nil || !slices.Equal(fake.Calls(), want) {
		t.Errorf("StartPackageUpdates() = %q, %v, Calls() = %q; want \"test/package-updates\", nil, %q", branch, err, fake.Calls(), want)
	}
}

// GIVEN main moved forward with a package release
// WHEN the test branch "test/one" is rebased on main
// THEN the folder is on "test/one"
// AND its commits are replayed on main, with the git hooks off
func TestRebaseOnMainReplaysTheBranch(t *testing.T) {
	// Arrange
	fake := toolruntest.New()

	// Act
	err := RebaseOnMain(fake, "test/one")

	// Assert
	want := []string{
		"git switch --quiet test/one",
		"git -c core.hooksPath=/dev/null rebase --quiet main",
	}
	if err != nil || !slices.Equal(fake.Calls(), want) {
		t.Errorf("RebaseOnMain() = %v, Calls() = %q; want nil, %q", err, fake.Calls(), want)
	}
}
