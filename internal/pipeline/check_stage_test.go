package pipeline

import (
	"slices"
	"testing"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun/toolruntest"
)

// GIVEN the git config setting pipeline.gitleaks names "/tools/gitleaks"
// WHEN the check stage runs
// THEN it runs the secret scan with "/tools/gitleaks"
func TestCheckStageRunsGitleaksFromConfig(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	fake.Reply("git config --type=path --get pipeline.gitleaks", toolruntest.Reply{Output: "/tools/gitleaks"})

	// Act
	_ = checkStage(fake)

	// Assert
	want := "/tools/gitleaks git --no-banner --redact --verbose --log-opts=HEAD ."
	if !slices.Contains(fake.Calls(), want) {
		t.Errorf("Calls() = %q; want it to hold %q", fake.Calls(), want)
	}
}
