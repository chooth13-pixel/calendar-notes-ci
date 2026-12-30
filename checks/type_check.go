package checks

import "github.com/chooth13-pixel/calendar-notes-ci/toolrun"

// TypeCheck runs a Node repo's own "typecheck" npm script, so each repo keeps its own TypeScript settings.
func TypeCheck(r toolrun.Runner) error {
	return r.Run("npm", "run", "--silent", "typecheck")
}
