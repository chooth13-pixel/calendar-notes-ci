package pipeline

import (
	"slices"
	"testing"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun/toolruntest"
)

// GIVEN the git config setting pipeline.gitCliff is missing, so git-cliff comes from the PATH
// WHEN the changelog stage runs from v1.2.3 to the next version 1.2.4
// THEN it adds the changelog section for v1.2.4, with the commits since v1.2.3
// AND it commits CHANGELOG.md as "docs: changelog for 1.2.4", with the git hooks off
func TestChangelogStageAddsAndCommitsSection(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	fake.Reply("git config --type=path --get pipeline.gitCliff", toolruntest.Reply{ExitCode: 1})

	// Act
	_ = changelogStage(fake, "v1.2.3", "1.2.4")

	// Assert
	want := []string{
		"git-cliff --config cliff.toml --unreleased --tag v1.2.4 --prepend CHANGELOG.md v1.2.3..HEAD",
		"git add CHANGELOG.md",
		"git -c core.hooksPath=/dev/null commit --quiet -m docs: changelog for 1.2.4",
	}
	calls := fake.Calls()
	at := slices.Index(calls, want[0])
	if at < 0 || len(calls) < at+len(want) || !slices.Equal(calls[at:at+len(want)], want) {
		t.Errorf("Calls() = %q; want %q in a row", calls, want)
	}
}

// GIVEN the git config setting pipeline.gitCliff is missing, so git-cliff comes from the PATH
// WHEN the changelog stage runs with no latest version, for the first version 0.1.0
// THEN it adds the changelog section for v0.1.0, with every commit
func TestChangelogStageAddsFirstSection(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	fake.Reply("git config --type=path --get pipeline.gitCliff", toolruntest.Reply{ExitCode: 1})

	// Act
	_ = changelogStage(fake, "", "0.1.0")

	// Assert
	want := "git-cliff --config cliff.toml --unreleased --tag v0.1.0 --prepend CHANGELOG.md"
	if !slices.Contains(fake.Calls(), want) {
		t.Errorf("Calls() = %q; want a call to %s", fake.Calls(), want)
	}
}
