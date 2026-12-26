package pipeline

import (
	"slices"
	"testing"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun/toolruntest"
)

// GIVEN the git config setting pipeline.gitCliff names "/tools/git-cliff"
// WHEN the changelog stage runs with no latest version, for the first version 0.1.0
// THEN it adds the changelog section for v0.1.0, with every commit with "/tools/git-cliff"
func TestChangelogStageAddsFirstSection(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	fake.Reply("git config --type=path --get pipeline.gitCliff", toolruntest.Reply{Output: "/tools/git-cliff"})

	// Act
	_ = changelogStage(fake, "", "0.1.0")

	// Assert
	want := "/tools/git-cliff --config cliff.toml --unreleased --tag v0.1.0 --prepend CHANGELOG.md"
	if !slices.Contains(fake.Calls(), want) {
		t.Errorf("Calls() = %q; want a call to %s", fake.Calls(), want)
	}
}
