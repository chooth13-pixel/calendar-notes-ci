package pipeline

import (
	"slices"
	"testing"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun/toolruntest"
)

// GIVEN a fake runner
// WHEN the move main stage runs
// THEN it fast-forwards main to the test branch's last commit
func TestMoveMainStageMovesMain(t *testing.T) {
	// Arrange
	fake := toolruntest.New()

	// Act
	_ = moveMainStage(fake)

	// Assert
	if !slices.Contains(fake.Calls(), "git fetch --quiet . HEAD:main") {
		t.Errorf("Calls() = %q; want a call to git fetch --quiet . HEAD:main", fake.Calls())
	}
}
