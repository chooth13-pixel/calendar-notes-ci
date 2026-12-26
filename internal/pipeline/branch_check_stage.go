package pipeline

import (
	"fmt"
	"strings"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun"
)

func branchCheckStage(r toolrun.Runner) (branch string, err error) {
	branch, err = r.Output("git", "branch", "--show-current")
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(branch, "test/") {
		return "", fmt.Errorf("the pipeline runs only on a test/* branch, not on %q", branch)
	}
	changes, err := r.Output("git", "status", "--porcelain")
	if err != nil {
		return "", err
	}
	if changes != "" {
		return "", fmt.Errorf("these files aren't committed; commit them on the test branch, or remove them, then run again:\n%s", changes)
	}
	if err := r.Run("git", "merge-base", "--is-ancestor", "main", "HEAD"); err != nil {
		return "", fmt.Errorf("%q doesn't hold main's latest commit, so main can't move to it; bring it up to date with main first: %w", branch, err)
	}
	return branch, nil
}
