package pipeline

import (
	"testing"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun/toolruntest"
)

// GIVEN the current branch is "test/one"
// WHEN the branch check stage runs
// THEN it passes
// AND it gives the branch name "test/one"
func TestBranchCheckStagePassesOnTestBranch(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	fake.Reply("git branch --show-current", toolruntest.Reply{Output: "test/one"})

	// Act
	branch, err := branchCheckStage(fake)

	// Assert
	if branch != "test/one" || err != nil {
		t.Errorf("branchCheckStage() = %q, %v; want \"test/one\", nil", branch, err)
	}
}
