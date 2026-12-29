package checks

import (
	"slices"
	"testing"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun/toolruntest"
)

// GIVEN the git config setting pipeline.gitleaks names "/tools/gitleaks"
// WHEN the shared checks run
// THEN it runs the secret scan with "/tools/gitleaks"
func TestRunRunsGitleaksFromConfig(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	fake.Reply("git config --type=path --get pipeline.gitleaks", toolruntest.Reply{Output: "/tools/gitleaks"})

	// Act
	_ = Run(fake)

	// Assert
	want := "/tools/gitleaks git --no-banner --redact --verbose --log-opts=HEAD ."
	if !slices.Contains(fake.Calls(), want) {
		t.Errorf("Calls() = %q; want it to hold %q", fake.Calls(), want)
	}
}

// GIVEN the git config setting pipeline.govulncheck names "/tools/govulncheck"
// WHEN the shared checks run
// THEN it runs the govulncheck scan with "/tools/govulncheck"
func TestRunRunsGovulncheckFromConfig(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	fake.Reply("git config --type=path --get pipeline.govulncheck", toolruntest.Reply{Output: "/tools/govulncheck"})

	// Act
	_ = Run(fake)

	// Assert
	want := "/tools/govulncheck ./..."
	if !slices.Contains(fake.Calls(), want) {
		t.Errorf("Calls() = %q; want it to hold %q", fake.Calls(), want)
	}
}

// GIVEN the git config setting pipeline.govulncheck is missing
// WHEN the shared checks run
// THEN their last step is the govulncheck scan from the PATH
// AND it runs after the tests
func TestRunEndsWithGovulncheckAfterTheTests(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	fake.Reply("git config --type=path --get pipeline.govulncheck", toolruntest.Reply{ExitCode: 1})

	// Act
	_ = Run(fake)

	// Assert
	calls := fake.Calls()
	if calls[len(calls)-1] != "govulncheck ./..." {
		t.Errorf("last call = %q; want %q", calls[len(calls)-1], "govulncheck ./...")
	}
	if slices.Index(calls, "go test ./...") > slices.Index(calls, "govulncheck ./...") {
		t.Errorf("Calls() = %q; want go test ./... before govulncheck ./...", calls)
	}
}
