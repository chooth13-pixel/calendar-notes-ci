package release

import (
	"fmt"
	"strings"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun"
)

const (
	packageUpdatesBranch = "test/package-updates"
	packageUpdatesCommit = "fix(security): update the system packages"
)

// StartPackageUpdates switches to a new test branch on main, whose one commit, an empty "fix(security)", makes the next version a release of the newest system packages, and returns the branch name. The git hooks are off, so no other run starts. It stops when a failed run's branch of that name holds a commit made by hand.
func StartPackageUpdates(r toolrun.Runner) (branch string, err error) {
	// Reason: the error is ignored, as there is usually no such branch.
	subjects, _ := r.Output("git", "log", "--format=%s", "main.."+packageUpdatesBranch)
	for subject := range strings.Lines(subjects) {
		subject = strings.TrimSpace(subject)
		if subject != packageUpdatesCommit && !strings.HasPrefix(subject, "docs: changelog for ") {
			return "", fmt.Errorf("%s holds a commit made by hand, %q, which a new package release would drop; finish that branch or delete it, then run again", packageUpdatesBranch, subject)
		}
	}
	// Reason: "-C" and not "-c", because a failed run keeps its branch, which would stop the next package release on its name.
	err = r.Run("git", "switch", "--quiet", "-C", packageUpdatesBranch, "main")
	if err != nil {
		return "", err
	}
	return packageUpdatesBranch, r.Run("git", "-c", "core.hooksPath=/dev/null", "commit", "--quiet", "--allow-empty", "-m", packageUpdatesCommit)
}

// RebaseOnMain switches to branch and replays its commits on main, with the git hooks off, so no other run starts. On a conflict it leaves the branch as it was.
func RebaseOnMain(r toolrun.Runner, branch string) error {
	err := r.Run("git", "switch", "--quiet", branch)
	if err != nil {
		return err
	}
	err = r.Run("git", "-c", "core.hooksPath=/dev/null", "rebase", "--quiet", "main")
	if err != nil {
		_ = r.Run("git", "rebase", "--abort")
		return fmt.Errorf("%s could not be rebased on main, so it stays as it was; bring it up to date with main by hand, which starts its run: %w", branch, err)
	}
	return nil
}
