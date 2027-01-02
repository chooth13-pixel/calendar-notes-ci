package scanreview_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/chooth13-pixel/calendar-notes-ci/scanreview"
	"github.com/chooth13-pixel/calendar-notes-ci/toolrun/toolruntest"
)

const grafanaScan = "trivy image --scanners vuln --severity HIGH,CRITICAL --quiet --format json docker.io/grafana/grafana:13.4.0"

func grafanaReport(findings ...string) toolruntest.Reply {
	return toolruntest.Reply{Output: fmt.Sprintf(`{"ArtifactName": "docker.io/grafana/grafana:13.4.0", "Results": [{"Target": "usr/share/grafana/bin/grafana", "Class": "lang-pkgs", "Vulnerabilities": [%s]}]}`, strings.Join(findings, ", "))}
}

func stdlibFinding(id string, version string) string {
	return fmt.Sprintf(`{"VulnerabilityID": %q, "Title": "Title of %s", "Description": "What %s does.", "Severity": "HIGH", "PkgName": "stdlib", "InstalledVersion": %q, "PkgIdentifier": {"PURL": "pkg:golang/stdlib@%s"}, "FixedVersion": "1.27.5"}`, id, id, id, version, version)
}

func grafanaReview(fake *toolruntest.Fake) scanreview.Review {
	return scanreview.Review{
		Runner: fake,
		Trivy:  "trivy",
		Images: []scanreview.Image{{Ref: "docker.io/grafana/grafana:13.4.0", Chart: "grafana 10.1.0"}},
	}
}

const acceptedCVE1 = `images:
  - image: docker.io/grafana/grafana
    version: 13.4.0
    chart: grafana 10.1.0
    findings:
      - finding: CVE-1
        title: Title of CVE-1
        description: What CVE-1 does.
        severity: HIGH
        packages:
          - pkg:golang/stdlib@v1.27.3
        files:
          - usr/share/grafana/bin/grafana
        fixed_in:
          - 1.27.5
        impact: a crash
        risk: reachable only from the local machine
        action: accept
        previous_action: ""
        reason: no fixed release yet.
        justification: ""
        until: "2027-01-17"
        reviewed: "2026-12-19"
`

// GIVEN no decisions file yet
// AND the scan of grafana 13.4.0, brought in by the chart grafana 10.1.0, finds CVE-1 in pkg:golang/stdlib@v1.27.3 in usr/share/grafana/bin/grafana
// WHEN the scan review runs
// THEN the decisions file has an undecided entry for CVE-1 under docker.io/grafana/grafana, at version 13.4.0, with the chart grafana 10.1.0
// AND the entry has the finding's title, description, severity, package, file and fixed version
func TestReviewRunAddsUndecidedEntry(t *testing.T) {
	// Arrange
	inRepoWithDecisions(t, "")
	fake := toolruntest.New()
	fake.Reply(grafanaScan, grafanaReport(stdlibFinding("CVE-1", "v1.27.3")))

	// Act
	err := grafanaReview(fake).Run()

	// Assert
	want := `images:
  - image: docker.io/grafana/grafana
    version: 13.4.0
    chart: grafana 10.1.0
    findings:
      - finding: CVE-1
        title: Title of CVE-1
        description: What CVE-1 does.
        severity: HIGH
        packages:
          - pkg:golang/stdlib@v1.27.3
        files:
          - usr/share/grafana/bin/grafana
        fixed_in:
          - 1.27.5
        impact: ""
        risk: ""
        action: undecided
        previous_action: ""
        reason: ""
        justification: ""
        until: ""
        reviewed: ""
`
	got := readFile(t, "security/exceptions.yaml")
	if err != nil || !strings.HasSuffix(got, want) {
		t.Errorf("Run() = %v, with the decisions file:\n%s\nwant it to end with:\n%s", err, got, want)
	}
}

// GIVEN the decisions file accepts CVE-1 in grafana
// AND the scan of grafana finds only CVE-2
// WHEN the scan review runs
// THEN the decisions file has no entry for CVE-1
func TestReviewRunDropsEntryNoLongerFound(t *testing.T) {
	// Arrange
	inRepoWithDecisions(t, acceptedCVE1)
	fake := toolruntest.New()
	fake.Reply(grafanaScan, grafanaReport(stdlibFinding("CVE-2", "v1.27.3")))

	// Act
	err := grafanaReview(fake).Run()

	// Assert
	got := readFile(t, "security/exceptions.yaml")
	if err != nil || strings.Contains(got, "finding: CVE-1") || !strings.Contains(got, "finding: CVE-2") {
		t.Errorf("Run() = %v, with the decisions file:\n%s\nwant CVE-2's entry and none for CVE-1", err, got)
	}
}

// GIVEN the decisions file accepts CVE-1 in grafana's pkg:golang/stdlib@v1.27.3
// AND the scan of grafana now finds CVE-1 in pkg:golang/stdlib@v1.27.4
// WHEN the scan review runs
// THEN CVE-1's entry is undecided, with the previous action accept
// AND it keeps its impact, risk, reason, end date and review date
func TestReviewRunReopensEntryWithNewPackage(t *testing.T) {
	// Arrange
	inRepoWithDecisions(t, acceptedCVE1)
	fake := toolruntest.New()
	fake.Reply(grafanaScan, grafanaReport(stdlibFinding("CVE-1", "v1.27.4")))

	// Act
	err := grafanaReview(fake).Run()

	// Assert
	want := `        packages:
          - pkg:golang/stdlib@v1.27.4
        files:
          - usr/share/grafana/bin/grafana
        fixed_in:
          - 1.27.5
        impact: a crash
        risk: reachable only from the local machine
        action: undecided
        previous_action: accept
        reason: no fixed release yet.
        justification: ""
        until: "2027-01-17"
        reviewed: "2026-12-19"
`
	got := readFile(t, "security/exceptions.yaml")
	if err != nil || !strings.HasSuffix(got, want) {
		t.Errorf("Run() = %v, with the decisions file:\n%s\nwant it to end with:\n%s", err, got, want)
	}
}
