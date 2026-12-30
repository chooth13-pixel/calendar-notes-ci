package checks

import (
	"slices"
	"testing"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun/toolruntest"
)

// GIVEN a Node repo with its own format and lint rules
// WHEN the format check and lint run
// THEN they run the repo's format:check script, then its lint script
func TestFormatLintRunsTheRepoScripts(t *testing.T) {
	// Arrange
	fake := toolruntest.New()

	// Act
	err := FormatLint(fake)

	// Assert
	want := []string{"npm run --silent format:check", "npm run --silent lint"}
	if err != nil || !slices.Equal(fake.Calls(), want) {
		t.Errorf("FormatLint() = %v, Calls() = %q; want nil, %q", err, fake.Calls(), want)
	}
}
