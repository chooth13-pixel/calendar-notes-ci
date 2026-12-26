package pipeline

import (
	"github.com/chooth13-pixel/calendar-notes-ci/toolrun"
)

func deleteBranchStage(r toolrun.Runner, branch string) error {
	err := r.Run("git", "switch", "--quiet", "main")
	if err != nil {
		return err
	}
	return r.Run("git", "branch", "--quiet", "-d", branch)
}
