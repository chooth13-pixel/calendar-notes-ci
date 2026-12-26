package pipeline

import (
	"slices"
	"testing"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun/toolruntest"
)

// GIVEN the current branch is "test/one"
// AND every file is committed
// WHEN the branch check stage runs
// THEN it passes
// AND it gives the branch name "test/one"
// AND it checks that every file is committed
func TestBranchCheckStagePassesOnTestBranch(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	fake.Reply("git branch --show-current", toolruntest.Reply{Output: "test/one"})
	fake.Reply("git status --porcelain", toolruntest.Reply{Output: ""})

	// Act
	branch, err := branchCheckStage(fake)

	// Assert
	if branch != "test/one" || err != nil {
		t.Errorf("branchCheckStage() = %q, %v; want \"test/one\", nil", branch, err)
	}
	if !slices.Contains(fake.Calls(), "git status --porcelain") {
		t.Errorf("Calls() = %q; want it to hold \"git status --porcelain\"", fake.Calls())
	}
}
