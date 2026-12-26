package secretscan_test

import (
	"slices"
	"testing"

	"github.com/chooth13-pixel/calendar-notes-ci/secretscan"
	"github.com/chooth13-pixel/calendar-notes-ci/toolrun/toolruntest"
)

// GIVEN gitleaks lives in "/tools/gitleaks"
// WHEN the secret scan runs with "/tools/gitleaks"
// THEN it runs that gitleaks over every commit in the history of HEAD
// AND it hides each secret it finds
func TestScanRunsGitleaksOverHistory(t *testing.T) {
	// Arrange
	fake := toolruntest.New()

	// Act
	_ = secretscan.Scan(fake, "/tools/gitleaks")

	// Assert
	want := []string{"/tools/gitleaks git --no-banner --redact --verbose --log-opts=HEAD ."}
	if !slices.Equal(fake.Calls(), want) {
		t.Errorf("Calls() = %q; want %q", fake.Calls(), want)
	}
}
