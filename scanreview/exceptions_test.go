package scanreview_test

import (
	"os"
	"strings"
	"testing"

	"github.com/chooth13-pixel/calendar-notes-ci/scanreview"
)

func inRepoWithDecisions(t *testing.T, decisions string) {
	t.Helper()
	t.Chdir(t.TempDir())
	err := os.Mkdir("security", 0o755)
	if err == nil {
		err = os.WriteFile("security/exceptions.yaml", []byte(decisions), 0o644)
	}
	if err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// GIVEN the decisions accept CVE-1 in traefik until 2027-01-17, naming the file usr/local/bin/traefik
// AND they accept CVE-2 in alpine until 2027-02-01, naming the package pkg:apk/alpine/busybox@1.37.0-r32 and no files
// WHEN the exceptions are written
// THEN the allow list skips CVE-1 in the path usr/local/bin/traefik until 2027-01-17
// AND it skips CVE-2 in the purl pkg:apk/alpine/busybox@1.37.0-r32 until 2027-02-01
func TestExceptionsWriteAllowsAcceptedFindings(t *testing.T) {
	// Arrange
	inRepoWithDecisions(t, `images:
  - image: docker.io/traefik
    findings:
      - finding: CVE-1
        packages: [pkg:golang/stdlib@v1.27.3]
        files: [usr/local/bin/traefik]
        action: accept
        reason: no fixed release yet.
        until: 2027-01-17
  - image: docker.io/alpine
    findings:
      - finding: CVE-2
        packages: [pkg:apk/alpine/busybox@1.37.0-r32]
        files: []
        action: accept
        reason: only reachable from inside the cluster.
        until: 2027-02-01
`)

	// Act
	err := scanreview.Exceptions{Repo: "calendar-notes-gitops"}.Write()

	// Assert
	want := `vulnerabilities:
  - id: CVE-1
    statement: no fixed release yet.
    paths:
      - usr/local/bin/traefik
    expired_at: 2027-01-17
  - id: CVE-2
    statement: only reachable from inside the cluster.
    purls:
      - pkg:apk/alpine/busybox@1.37.0-r32
    expired_at: 2027-02-01
`
	got := readFile(t, ".trivyignore.yaml")
	if err != nil || !strings.HasSuffix(got, want) {
		t.Errorf("Write() = %v, with .trivyignore.yaml:\n%s\nwant it to end with:\n%s", err, got, want)
	}
}

// GIVEN the decisions state CVE-3 in grafana/grafana is not affected, reviewed on 2026-12-19
// AND its reason is "the hostnames come from the repo" and its justification is vulnerable_code_cannot_be_controlled_by_adversary
// WHEN the exceptions are written for the repo calendar-notes-platform
// THEN the VEX document is named after calendar-notes-platform, with the time 2026-12-19
// AND it states CVE-3 is not affected in index.docker.io/grafana/grafana's package pkg:golang/stdlib@v1.27.3, with that reason and justification
func TestExceptionsWriteStatesNotAffectedFindings(t *testing.T) {
	// Arrange
	inRepoWithDecisions(t, `images:
  - image: grafana/grafana
    findings:
      - finding: CVE-3
        packages: [pkg:golang/stdlib@v1.27.3]
        action: not-affected
        reason: the hostnames come from the repo
        justification: vulnerable_code_cannot_be_controlled_by_adversary
        reviewed: 2026-12-19
`)

	// Act
	err := scanreview.Exceptions{Repo: "calendar-notes-platform"}.Write()

	// Assert
	want := `{
  "@context": "https://openvex.dev/ns/v0.2.0",
  "@id": "urn:calendar-notes-platform:vex:third-party-images",
  "author": "calendar-notes-platform maintainers",
  "tooling": "github.com/chooth13-pixel/calendar-notes-ci/cmd/exceptions",
  "timestamp": "2026-12-19T00:00:00Z",
  "version": 1,
  "statements": [
    {
      "vulnerability": {
        "name": "CVE-3"
      },
      "products": [
        {
          "@id": "pkg:oci/grafana?repository_url=index.docker.io/grafana/grafana",
          "subcomponents": [
            {
              "@id": "pkg:golang/stdlib@v1.27.3"
            }
          ]
        }
      ],
      "status": "not_affected",
      "justification": "vulnerable_code_cannot_be_controlled_by_adversary",
      "impact_statement": "the hostnames come from the repo"
    }
  ]
}
`
	got := readFile(t, "vex.openvex.json")
	if err != nil || got != want {
		t.Errorf("Write() = %v, with vex.openvex.json:\n%s\nwant:\n%s", err, got, want)
	}
}

// GIVEN the decisions accept CVE-4 in loki until 2027-01-17, naming the package pkg:golang/stdlib@v1.27.3
// AND CVE-4 in grafana, with the same package, is still undecided
// WHEN the exceptions are written
// THEN the allow list has no entries
func TestExceptionsWriteLeavesOutFindingOpenElsewhere(t *testing.T) {
	// Arrange
	inRepoWithDecisions(t, `images:
  - image: grafana/loki
    findings:
      - finding: CVE-4
        packages: [pkg:golang/stdlib@v1.27.3]
        action: accept
        reason: no fixed release yet.
        until: 2027-01-17
  - image: grafana/grafana
    findings:
      - finding: CVE-4
        packages: [pkg:golang/stdlib@v1.27.3]
        action: undecided
`)

	// Act
	err := scanreview.Exceptions{Repo: "calendar-notes-platform"}.Write()

	// Assert
	got := readFile(t, ".trivyignore.yaml")
	if err != nil || !strings.HasSuffix(got, "vulnerabilities: []\n") {
		t.Errorf("Write() = %v, with .trivyignore.yaml:\n%s\nwant no entries", err, got)
	}
}

// GIVEN the decisions accept CVE-1 in traefik until 2027-01-17
// AND the exception files were written from them
// WHEN the exceptions are checked
// THEN the check passes
func TestExceptionsCheckPassesWhenFilesMatch(t *testing.T) {
	// Arrange
	inRepoWithDecisions(t, `images:
  - image: traefik
    findings:
      - finding: CVE-1
        files: [usr/local/bin/traefik]
        action: accept
        reason: no fixed release yet.
        until: 2027-01-17
`)
	exceptions := scanreview.Exceptions{Repo: "calendar-notes-gitops"}
	err := exceptions.Write()
	if err != nil {
		t.Fatal(err)
	}

	// Act
	err = exceptions.Check()

	// Assert
	if err != nil {
		t.Errorf("Check() = %v; want nil", err)
	}
}
