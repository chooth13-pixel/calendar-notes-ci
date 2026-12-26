// Package secretscan scans a repo's git history for secrets with gitleaks.
package secretscan

import (
	"github.com/chooth13-pixel/calendar-notes-ci/toolrun"
)

func Scan(r toolrun.Runner, gitleaks string) error {
	err := r.Run(gitleaks, "git", "--no-banner", "--redact", "--verbose", "--log-opts=HEAD", ".")
	if err != nil {
		return err
	}
	return nil
}
