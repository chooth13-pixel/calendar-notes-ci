package scanreview

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/chooth13-pixel/calendar-notes-ci/registry"
)

type report struct {
	ArtifactName string
	Results      []struct {
		Target          string
		Class           string
		Vulnerabilities []vulnerability
	}
}

type vulnerability struct {
	VulnerabilityID  string
	Title            string
	Description      string
	Severity         string
	PkgName          string
	InstalledVersion string
	PkgIdentifier    struct {
		PURL string
	}
	FixedVersion string
}

type row struct {
	image       string
	finding     string
	title       string
	description string
	severity    string
	pkg         string
	fixed       string
	file        string
}

var (
	imageTag     = regexp.MustCompile(`:[^:/]*$`)
	imageVersion = regexp.MustCompile(`:([^:/]*)$`)
)

func (r run) currentFindings() (decisionsFile, error) {
	var rows []row
	for _, image := range r.Images {
		data, err := r.reportFor(image.Ref)
		if err != nil {
			return decisionsFile{}, err
		}
		var scan report
		err = json.Unmarshal(data, &scan)
		if err != nil {
			return decisionsFile{}, fmt.Errorf("reading the scan report of %s: %w", image.Ref, err)
		}
		rows = append(rows, findingRows(scan)...)
	}
	return groupFindings(rows, r.Images), nil
}

func (r run) reportFor(image string) ([]byte, error) {
	kept := keptReport(image)
	if kept != "" {
		fmt.Printf("Using the report kept after a failed scan, %s, in place of %s.\n", kept, image)
		return os.ReadFile(kept)
	}
	args := []string{"image", "--scanners", "vuln", "--severity", "HIGH,CRITICAL"}
	if strings.HasPrefix(image, registry.Address+"/") {
		// Reason: without "--image-src remote", Trivy could read this machine's copy of an image from the local registry, and name it by another address than the VEX statements do.
		args = append(args, "--image-src", "remote")
	}
	out, err := r.Runner.Output(r.Trivy, append(args, "--quiet", "--format", "json", image)...)
	return []byte(out), err
}

func keptReport(image string) string {
	repository := imageTag.ReplaceAllString(image, "")
	reports, _ := filepath.Glob(filepath.Join(keptReports, "*.json"))
	for _, report := range reports {
		data, err := os.ReadFile(report)
		if err != nil {
			continue
		}
		var scan struct {
			ArtifactName string
		}
		if json.Unmarshal(data, &scan) == nil && imageTag.ReplaceAllString(scan.ArtifactName, "") == repository {
			return report
		}
	}
	return ""
}

func findingRows(scan report) []row {
	var rows []row
	for _, result := range scan.Results {
		file := ""
		if result.Class == "lang-pkgs" {
			file = result.Target
		}
		for _, v := range result.Vulnerabilities {
			rows = append(rows, row{
				image:       scan.ArtifactName,
				finding:     v.VulnerabilityID,
				title:       title(v),
				description: v.Description,
				severity:    v.Severity,
				pkg:         packageID(v),
				fixed:       v.FixedVersion,
				file:        file,
			})
		}
	}
	return rows
}

// Reason: Trivy's title for a Go library's finding is its description cut off at about 70 characters.
func title(v vulnerability) string {
	if v.Title != "" && !strings.HasSuffix(v.Title, " ...") {
		return v.Title
	}
	first, _, _ := strings.Cut(v.Description, "\n")
	if end := strings.Index(first, ". "); end >= 0 {
		return first[:end+1]
	}
	return first
}

func packageID(v vulnerability) string {
	id := v.PkgIdentifier.PURL
	if id == "" {
		id = v.PkgName + "@" + v.InstalledVersion
	}
	id, _, _ = strings.Cut(id, "?")
	return id
}

func groupFindings(rows []row, images []Image) decisionsFile {
	file := decisionsFile{Images: []imageEntry{}}
	for _, imageRows := range groupBy(rows, func(r row) string { return r.image }) {
		repository := imageTag.ReplaceAllString(imageRows[0].image, "")
		image := imageEntry{Image: repository, Chart: chartOf(imageRows[0].image, images)}
		if version := imageVersion.FindStringSubmatch(imageRows[0].image); version != nil {
			image.Version = version[1]
		}
		for _, findingRows := range groupBy(imageRows, func(r row) string { return r.finding }) {
			first := findingRows[0]
			image.Findings = append(image.Findings, entry{
				Finding:     first.finding,
				Title:       first.title,
				Description: first.description,
				Severity:    first.severity,
				Packages:    unique(findingRows, func(r row) string { return r.pkg }),
				Files:       unique(findingRows, func(r row) string { return r.file }),
				FixedIn:     unique(findingRows, func(r row) string { return r.fixed }),
			})
		}
		file.Images = append(file.Images, image)
	}
	return file
}

func groupBy(rows []row, key func(row) string) [][]row {
	var groups [][]row
	index := map[string]int{}
	for _, r := range rows {
		i, found := index[key(r)]
		if !found {
			i = len(groups)
			index[key(r)] = i
			groups = append(groups, nil)
		}
		groups[i] = append(groups[i], r)
	}
	return groups
}

func unique(rows []row, value func(row) string) []string {
	values := []string{}
	for _, r := range rows {
		if v := value(r); v != "" {
			values = append(values, v)
		}
	}
	slices.Sort(values)
	return slices.Compact(values)
}

func chartOf(ref string, images []Image) string {
	var charts []string
	for _, image := range images {
		if image.Ref == ref && image.Chart != "" && !slices.Contains(charts, image.Chart) {
			charts = append(charts, image.Chart)
		}
	}
	return strings.Join(charts, ", ")
}
