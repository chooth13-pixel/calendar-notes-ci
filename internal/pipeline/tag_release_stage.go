package pipeline

import "github.com/chooth13-pixel/calendar-notes-ci/toolrun"

func tagReleaseStage(r toolrun.Runner, nextVersion string) error {
	err := r.Run("git", "tag", "-s", "v"+nextVersion, "-m", "Version "+nextVersion)
	if err != nil {
		return err
	}
	return nil
}
