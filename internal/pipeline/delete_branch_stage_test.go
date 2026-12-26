package pipeline

import (
	"slices"
	"testing"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun/toolruntest"
)

// GIVEN a fake runner
// WHEN the delete branch stage runs for the branch "test/one"
// THEN it switches to main
// AND it deletes "test/one"
func TestDeleteBranchStageSwitchesAndDeletes(t *testing.T) {
	// Arrange
	fake := toolruntest.New()

	// Act
	_ = deleteBranchStage(fake, "test/one")

	// Assert
	want := []string{
		"git switch --quiet main",
		"git branch --quiet -d test/one",
	}
	calls := fake.Calls()
	at := slices.Index(calls, want[0])
	if at < 0 || len(calls) < at+len(want) || !slices.Equal(calls[at:at+len(want)], want) {
		t.Errorf("Calls() = %q; want %q in a row", calls, want)
	}
}
