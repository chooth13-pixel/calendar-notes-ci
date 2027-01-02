// Package commitmsg checks that commit messages follow Conventional Commits.
package commitmsg

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun"
)

var typePattern = regexp.MustCompile(`^(feat|fix|docs|test|refactor|perf|ci|chore|build|style|revert)(\([a-z0-9-]+\))?!?: [^ ]`)

const example = `start it with a type and a short summary, such as "feat: add the week view" or "fix(security): escape event titles". Types: feat, fix, docs, test, refactor, perf, ci, chore, build, style and revert`

// CheckMessage checks a commit message as git hands it to the commit-msg hook: its first line that is neither blank nor a "#" comment is the subject.
func CheckMessage(message string) error {
	subject := ""
	for line := range strings.Lines(message) {
		line = strings.TrimRight(line, "\r\n")
		if strings.HasPrefix(line, "#") || strings.TrimSpace(line) == "" {
			continue
		}
		subject = line
		break
	}
	if !hasType(subject) {
		return fmt.Errorf("the commit message %q has no type: %s", subject, example)
	}
	return nil
}

func CheckRange(r toolrun.Runner, commitRange string) error {
	commits, err := r.Output("git", "log", "--format=%h %s", commitRange)
	if err != nil {
		return err
	}
	lines := strings.Split(commits, "\n")
	badCommits := []string{}
	for _, line := range lines {
		if line == "" {
			continue
		}
		_, subject, _ := strings.Cut(line, " ")
		if !hasType(subject) {
			badCommits = append(badCommits, line)
		}
	}
	if len(badCommits) > 0 {
		return fmt.Errorf("these commits have no type in their message:\n%s\nReword each one: %s", strings.Join(badCommits, "\n"), example)
	}
	return nil
}

func hasType(subject string) bool {
	return typePattern.MatchString(subject) || strings.HasPrefix(subject, "Merge ")
}
