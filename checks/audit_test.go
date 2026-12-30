package checks

import (
	"os"
	"testing"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun/toolruntest"
)

const highFinding = `{"vulnerabilities":{"tar":{"via":[{"url":"https://github.com/advisories/GHSA-aaaa-bbbb-cccc","severity":"high","name":"tar","title":"Path traversal"}]},"npm-pack":{"via":["tar"]}}}`

func writeAllowList(t *testing.T, content string) {
	t.Helper()
	t.Chdir(t.TempDir())
	err := os.WriteFile("audit-allow.json", []byte(content), 0o600)
	if err != nil {
		t.Fatal(err)
	}
}

// GIVEN npm audit finds one high finding, "GHSA-aaaa-bbbb-cccc"
// AND audit-allow.json lists it until "2027-01-31"
// WHEN the audit runs on "2026-12-30"
// THEN they pass
func TestAuditPassesAnAllowedHighFinding(t *testing.T) {
	// Arrange
	writeAllowList(t, `[{"id":"GHSA-aaaa-bbbb-cccc","reason":"no fix yet, not reachable","until":"2027-01-31"}]`)
	fake := toolruntest.New()
	fake.Reply("npm audit --json", toolruntest.Reply{Output: highFinding, ExitCode: 1})

	// Act
	err := Audit(fake, "2026-12-30")

	// Assert
	if err != nil {
		t.Errorf("Audit() = %v; want nil", err)
	}
}
