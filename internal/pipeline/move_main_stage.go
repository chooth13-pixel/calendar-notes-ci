package pipeline

import (
	"github.com/chooth13-pixel/calendar-notes-ci/toolrun"
)

func moveMainStage(r toolrun.Runner) error {
	err := r.Run("git", "fetch", "--quiet", ".", "HEAD:main")
	if err != nil {
		return err
	}
	return nil
}
