package pipeline

import (
	"slices"
	"testing"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun/toolruntest"
)

// GIVEN a fake runner
// WHEN the tag release stage runs for version 1.2.4
// THEN it makes the signed tag v1.2.4
func TestTagReleaseStageTagsSigned(t *testing.T) {
	// Arrange
	fake := toolruntest.New()

	// Act
	_ = tagReleaseStage(fake, "1.2.4")

	// Assert
	if !slices.Contains(fake.Calls(), "git tag -s v1.2.4 -m Version 1.2.4") {
		t.Errorf("Calls() = %q; want a call to git tag -s v1.2.4 -m Version 1.2.4", fake.Calls())
	}
}
