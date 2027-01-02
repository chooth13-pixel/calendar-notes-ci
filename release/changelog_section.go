package release

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun"
)

const changelogSubject = "docs: changelog for "

var sectionStart = regexp.MustCompile(`(?m)^## `)

// AddChangelogSection is AddChangelog for a repo whose sections aren't named v<version>: it adds a section under heading, such as "web 2.2.0 (2027-01-02)", above the older ones in CHANGELOG.md, from the commits since main's last changelog commit, or since main when it has none, and commits it as "docs: changelog for <name>" with the git hooks off.
func AddChangelogSection(r toolrun.Runner, heading string, name string) error {
	section, err := buildSection(r, heading)
	if err != nil {
		return err
	}
	err = insertSection(section)
	if err != nil {
		return err
	}
	err = r.Run("git", "add", "CHANGELOG.md")
	if err != nil {
		return err
	}
	err = r.Run("git", "-c", "core.hooksPath=/dev/null", "commit", "--quiet", "-m", changelogSubject+name)
	if err != nil {
		return err
	}
	fmt.Println("CHANGELOG.md has a new section: " + heading + ".")
	return nil
}

func buildSection(r toolrun.Runner, heading string) (string, error) {
	gitCliffPath, err := toolrun.Path(r, "pipeline.gitCliff", "git-cliff")
	if err != nil {
		return "", err
	}
	start, err := lastChangelogCommit(r)
	if err != nil {
		return "", err
	}
	section, err := r.Output(gitCliffPath, "--config", "cliff.toml", "--unreleased", "--tag", heading, start+"..HEAD")
	if err != nil {
		return "", err
	}
	if section == "" {
		return "## " + heading, nil
	}
	return section, nil
}

// Reason: it reads main, not HEAD, because a failed run can leave its own changelog commit on the test branch, and the next run would then leave out the changes before it.
func lastChangelogCommit(r toolrun.Runner) (string, error) {
	commits, err := r.Output("git", "log", "--format=%H %s", "main")
	if err != nil {
		return "", err
	}
	for commit := range strings.Lines(commits) {
		hash, subject, _ := strings.Cut(commit, " ")
		if strings.HasPrefix(subject, changelogSubject) {
			return hash, nil
		}
	}
	return "main", nil
}

func insertSection(section string) error {
	changelog, err := os.ReadFile("CHANGELOG.md")
	if err != nil {
		return err
	}
	text := string(changelog)
	newest := sectionStart.FindStringIndex(text)
	if newest == nil {
		text += "\n" + section + "\n"
	} else {
		text = text[:newest[0]] + section + "\n\n" + text[newest[0]:]
	}
	return os.WriteFile("CHANGELOG.md", []byte(text), 0o644)
}
