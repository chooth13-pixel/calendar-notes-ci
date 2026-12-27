// Package pipeline runs the ci repo's checks and release steps on a test branch.
package pipeline

import (
	"github.com/chooth13-pixel/calendar-notes-ci/checks"
	"github.com/chooth13-pixel/calendar-notes-ci/release"
	"github.com/chooth13-pixel/calendar-notes-ci/toolrun"
)

// Run works through the stages in order and returns the first stage's error.
func Run(r toolrun.Runner) error {
	branch, err := release.CheckBranch(r)
	if err != nil {
		return err
	}
	err = checks.Run(r)
	if err != nil {
		return err
	}
	newestVersion, nextVersion, err := release.NextVersion(r)
	if err != nil {
		return err
	}
	err = release.AddChangelog(r, newestVersion, nextVersion)
	if err != nil {
		return err
	}
	err = release.MoveMain(r)
	if err != nil {
		return err
	}
	err = release.Tag(r, nextVersion)
	if err != nil {
		return err
	}
	return release.DeleteBranch(r, branch)
}
