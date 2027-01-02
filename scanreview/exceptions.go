package scanreview

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

const (
	allowListPath = ".trivyignore.yaml"
	vexPath       = "vex.openvex.json"
	exceptionsCmd = "github.com/chooth13-pixel/calendar-notes-ci/cmd/exceptions"
)

const allowListGuide = `Made by "go run ` + exceptionsCmd + `" from ` + decisionsPath + `: edit that file, not this one.
The allow list of the third-party image scan: high or critical findings whose risky code does run here, reviewed and accepted for now. Trivy skips each one until its end date, after which it stops the run again. Each entry names the files in the image (paths) for a program's own libraries, or the packages (purls) for system packages, so the same finding elsewhere still stops the run.`

// Exceptions writes a repo's two exception files from its decisions file, in the repo's top folder: the allow list (.trivyignore.yaml) from the accepted findings that have an end date, and the VEX statements (vex.openvex.json) from the not-affected findings that have a justification. Repo is the repo's name, such as calendar-notes-gitops, which the VEX document is named after.
type Exceptions struct {
	Repo string
}

// Write writes both exception files.
func (e Exceptions) Write() error {
	allowList, vex, err := e.files()
	if err != nil {
		return err
	}
	err = os.WriteFile(allowListPath, allowList, 0o644)
	if err != nil {
		return err
	}
	return os.WriteFile(vexPath, vex, 0o644)
}

// Check passes when both exception files hold what Write would write.
func (e Exceptions) Check() error {
	allowList, vex, err := e.files()
	if err != nil {
		return err
	}
	var stale []string
	for path, want := range map[string][]byte{allowListPath: allowList, vexPath: vex} {
		got, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(got, want) {
			stale = append(stale, path)
		}
	}
	if len(stale) > 0 {
		slices.Sort(stale)
		return fmt.Errorf("%s don't match %s. Run \"go run %s\", and commit the files it writes", strings.Join(stale, " and "), decisionsPath, exceptionsCmd)
	}
	return nil
}

func (e Exceptions) files() ([]byte, []byte, error) {
	decisions, err := readDecisions()
	if err != nil {
		return nil, nil, err
	}
	allowList, err := writeYAML(allowListFile{Vulnerabilities: allowListEntries(decisions)}, allowListGuide)
	if err != nil {
		return nil, nil, err
	}
	vex, err := vexDocument(decisions, e.Repo)
	if err != nil {
		return nil, nil, err
	}
	return allowList, vex, nil
}

type allowListFile struct {
	Vulnerabilities []allowListEntry `yaml:"vulnerabilities"`
}

type allowListEntry struct {
	ID        string    `yaml:"id"`
	Statement string    `yaml:"statement"`
	Paths     []string  `yaml:"paths,omitempty"`
	Purls     []string  `yaml:"purls,omitempty"`
	ExpiredAt yaml.Node `yaml:"expired_at"`
}

// Reason: an allow list entry is not tied to an image, so it would also skip the finding in another image, before anyone decided on it there.
func allowListEntries(decisions decisionsFile) []allowListEntry {
	openItems := map[string][]string{}
	for _, image := range decisions.Images {
		for _, finding := range image.Findings {
			if finding.Action != accept && finding.Action != notAffected {
				openItems[finding.Finding] = append(openItems[finding.Finding], slices.Concat(finding.Packages, finding.Files)...)
			}
		}
	}
	entries := []allowListEntry{}
	for _, image := range decisions.Images {
		for _, finding := range image.Findings {
			if finding.Action != accept || finding.Until == "" {
				continue
			}
			items := slices.Concat(finding.Packages, finding.Files)
			if slices.ContainsFunc(openItems[finding.Finding], func(item string) bool { return slices.Contains(items, item) }) {
				continue
			}
			entry := allowListEntry{
				ID:        finding.Finding,
				Statement: finding.Reason,
				ExpiredAt: yaml.Node{Kind: yaml.ScalarNode, Tag: "!!timestamp", Value: finding.Until},
			}
			if len(finding.Files) > 0 {
				entry.Paths = finding.Files
			} else {
				entry.Purls = finding.Packages
			}
			entries = append(entries, entry)
		}
	}
	return entries
}

type vexFile struct {
	Context    string         `json:"@context"`
	ID         string         `json:"@id"`
	Author     string         `json:"author"`
	Tooling    string         `json:"tooling"`
	Timestamp  string         `json:"timestamp,omitempty"`
	Version    int            `json:"version"`
	Statements []vexStatement `json:"statements"`
}

type vexStatement struct {
	Vulnerability   vexName      `json:"vulnerability"`
	Products        []vexProduct `json:"products"`
	Status          string       `json:"status"`
	Justification   string       `json:"justification"`
	ImpactStatement string       `json:"impact_statement"`
}

type vexName struct {
	Name string `json:"name"`
}

type vexProduct struct {
	ID            string  `json:"@id"`
	Subcomponents []vexID `json:"subcomponents"`
}

type vexID struct {
	ID string `json:"@id"`
}

func vexDocument(decisions decisionsFile, repo string) ([]byte, error) {
	statements := []vexStatement{}
	var reviewed []string
	for _, image := range decisions.Images {
		repository := registryRepository(image.Image)
		for _, finding := range image.Findings {
			if finding.Action != notAffected || finding.Justification == "" {
				continue
			}
			subcomponents := []vexID{}
			for _, pkg := range finding.Packages {
				subcomponents = append(subcomponents, vexID{ID: pkg})
			}
			statements = append(statements, vexStatement{
				Vulnerability:   vexName{Name: finding.Finding},
				Products:        []vexProduct{{ID: "pkg:oci/" + repository[strings.LastIndex(repository, "/")+1:] + "?repository_url=" + repository, Subcomponents: subcomponents}},
				Status:          "not_affected",
				Justification:   finding.Justification,
				ImpactStatement: finding.Reason,
			})
			if finding.Reviewed != "" {
				reviewed = append(reviewed, finding.Reviewed)
			}
		}
	}
	document := vexFile{
		Context:    "https://openvex.dev/ns/v0.2.0",
		ID:         "urn:" + repo + ":vex:third-party-images",
		Author:     repo + " maintainers",
		Tooling:    exceptionsCmd,
		Version:    1,
		Statements: statements,
	}
	if len(reviewed) > 0 {
		document.Timestamp = slices.Max(reviewed) + "T00:00:00Z"
	}
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	err := encoder.Encode(document)
	return out.Bytes(), err
}

var hasRegistry = regexp.MustCompile(`^[^/]*[.:][^/]*/`)

// Reason: trivy matches a VEX product by its full repository address, so an image on Docker Hub, named as grafana/grafana or docker.io/grafana/grafana, is given its full address, index.docker.io/grafana/grafana.
func registryRepository(image string) string {
	if !hasRegistry.MatchString(image) {
		image = "docker.io/" + image
	}
	name, onDockerHub := strings.CutPrefix(image, "docker.io/")
	if !onDockerHub {
		return image
	}
	if !strings.Contains(name, "/") {
		name = "library/" + name
	}
	return "index.docker.io/" + name
}
