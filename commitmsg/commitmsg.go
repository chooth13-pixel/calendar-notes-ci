// Package commitmsg checks that commit messages follow Conventional Commits.
package commitmsg

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun"
)

var typePattern = regexp.MustCompile(`^(feat|fix|docs|test|refactor|perf|ci|chore|build|style|revert)(\([a-z0-9-]+\))?!?: [^ ]`)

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
		matched := typePattern.MatchString(subject)
		if !matched && !strings.HasPrefix(subject, "Merge ") {
			badCommits = append(badCommits, line)
		}
	}
	if len(badCommits) > 0 {
		return fmt.Errorf("these commits have no type in their message:\n%s\nReword each one: start it with a type and a short summary, such as \"feat: add the week view\" or \"fix(security): escape event titles\". Types: feat, fix, docs, test, refactor, perf, ci, chore, build, style and revert", strings.Join(badCommits, "\n"))
	}
	return nil
}
