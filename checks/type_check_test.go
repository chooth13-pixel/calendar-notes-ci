package checks

import (
	"slices"
	"testing"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun/toolruntest"
)

// GIVEN a Node repo with its own TypeScript settings
// WHEN the type check runs
// THEN it runs the repo's typecheck script
func TestTypeCheckRunsTheRepoScript(t *testing.T) {
	// Arrange
	fake := toolruntest.New()

	// Act
	err := TypeCheck(fake)

	// Assert
	want := []string{"npm run --silent typecheck"}
	if err != nil || !slices.Equal(fake.Calls(), want) {
		t.Errorf("TypeCheck() = %v, Calls() = %q; want nil, %q", err, fake.Calls(), want)
	}
}
