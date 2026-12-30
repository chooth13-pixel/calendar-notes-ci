package checks

import "github.com/chooth13-pixel/calendar-notes-ci/toolrun"

// FormatLint runs a Node repo's own "format:check" and "lint" npm scripts, so each repo keeps its own rules.
func FormatLint(r toolrun.Runner) error {
	for _, script := range []string{"format:check", "lint"} {
		err := r.Run("npm", "run", "--silent", script)
		if err != nil {
			return err
		}
	}
	return nil
}
