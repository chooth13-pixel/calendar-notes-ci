package checks

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun"
)

// AllowEntry is one entry of a repo's audit-allow.json: an npm audit finding by its advisory ID, such as "GHSA-xxxx-xxxx-xxxx", that doesn't stop the run until the day after until, a date such as "2027-01-31".
type AllowEntry struct {
	ID     string `json:"id"`
	Reason string `json:"reason"`
	Until  string `json:"until"`
}

type auditReport struct {
	Vulnerabilities map[string]struct {
		Via []json.RawMessage `json:"via"`
	} `json:"vulnerabilities"`
	Error *struct {
		Summary string `json:"summary"`
	} `json:"error"`
}

type advisory struct {
	URL      string `json:"url"`
	Severity string `json:"severity"`
	Name     string `json:"name"`
	Title    string `json:"title"`
}

// Audit runs a Node repo's npm audit, in which a high or critical finding stops the run unless audit-allow.json lists it until today or later. today is the UTC date, such as "2026-12-30".
func Audit(r toolrun.Runner, today string) error {
	file, err := os.ReadFile("audit-allow.json")
	if err != nil {
		return err
	}
	var allowList []AllowEntry
	err = json.Unmarshal(file, &allowList)
	if err != nil {
		return fmt.Errorf("audit-allow.json: %w", err)
	}
	// Reason: npm audit exits with an error when it finds anything, so the report is read whatever its exit code.
	output, _ := r.Output("npm", "audit", "--json")
	var report auditReport
	err = json.Unmarshal([]byte(output), &report)
	if err != nil {
		return fmt.Errorf("npm audit gave no report: %w", err)
	}
	if report.Error != nil {
		return fmt.Errorf("npm audit failed: %s", report.Error.Summary)
	}
	findings := listFindings(report)
	blocking := 0
	for _, finding := range findings {
		note := judge(finding, allowList, today)
		if strings.HasPrefix(note, "blocks") {
			blocking++
		}
		fmt.Printf("%s %s %s %s\n  %s\n", finding.Severity, finding.Name, advisoryID(finding.URL), finding.Title, note)
	}
	fmt.Printf("%d vulnerabilities found, %d block the run.\n", len(findings), blocking)
	if blocking > 0 {
		return fmt.Errorf("%d npm audit findings block the run (see above)", blocking)
	}
	return nil
}

func listFindings(report auditReport) []advisory {
	var findings []advisory
	for _, library := range report.Vulnerabilities {
		for _, via := range library.Via {
			var found advisory
			// Reason: npm audit also lists every package that only pulls in a flagged package, as a "via" that is a package name, not an advisory, so it is skipped.
			if json.Unmarshal(via, &found) != nil {
				continue
			}
			if !slices.Contains(findings, found) {
				findings = append(findings, found)
			}
		}
	}
	slices.SortFunc(findings, func(a, b advisory) int {
		return strings.Compare(a.Name+" "+a.URL, b.Name+" "+b.URL)
	})
	return findings
}

func advisoryID(url string) string {
	return url[strings.LastIndex(url, "/")+1:]
}

func judge(finding advisory, allowList []AllowEntry, today string) string {
	if finding.Severity != "high" && finding.Severity != "critical" {
		return "shown only"
	}
	index := slices.IndexFunc(allowList, func(entry AllowEntry) bool { return entry.ID == advisoryID(finding.URL) })
	if index < 0 {
		return "blocks the run: not on the allow list"
	}
	entry := allowList[index]
	// Reason: today and until are dates written as YYYY-MM-DD, so they compare as text.
	if today > entry.Until {
		return "blocks the run: allow list entry ended " + entry.Until
	}
	return "allowed until " + entry.Until + ": " + entry.Reason
}
