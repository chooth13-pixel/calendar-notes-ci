// Package release holds the steps a repo's pipeline runs on a test branch around its own checks: the branch check first, then the version, changelog, move main, tag and delete branch steps once the checks pass.
package release

import (
	"fmt"
	"strings"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun"
)

// CheckBranch refuses any branch but test/<name>, uncommitted files, and a branch that doesn't hold main's latest commit, and returns the branch name.
func CheckBranch(r toolrun.Runner) (branch string, err error) {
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

func MoveMain(r toolrun.Runner) error {
	return r.Run("git", "fetch", "--quiet", ".", "HEAD:main")
}

// Tag makes the signed tag v<version>.
func Tag(r toolrun.Runner, version string) error {
	return r.Run("git", "tag", "-s", "v"+version, "-m", "Version "+version)
}

// DeleteBranch switches to main and deletes branch.
func DeleteBranch(r toolrun.Runner, branch string) error {
	err := r.Run("git", "switch", "--quiet", "main")
	if err != nil {
		return err
	}
	return r.Run("git", "branch", "--quiet", "-d", branch)
}
