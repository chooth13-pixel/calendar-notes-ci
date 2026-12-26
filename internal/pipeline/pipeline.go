// Package pipeline runs the ci repo's checks and release steps on a test branch.
package pipeline

import "github.com/chooth13-pixel/calendar-notes-ci/toolrun"

// Run works through the stages in order and returns the first stage's error.
func Run(r toolrun.Runner) error {
	branch, err := branchCheckStage(r)
	if err != nil {
		return err
	}
	err = checkStage(r)
	if err != nil {
		return err
	}
	newestVersion, nextVersion, err := versionStage(r)
	if err != nil {
		return err
	}
	err = changelogStage(r, newestVersion, nextVersion)
	if err != nil {
		return err
	}
	err = moveMainStage(r)
	if err != nil {
		return err
	}
	err = tagReleaseStage(r, nextVersion)
	if err != nil {
		return err
	}
	return deleteBranchStage(r, branch)
}
