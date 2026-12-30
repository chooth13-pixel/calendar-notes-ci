// Package checks runs the checks every repo's pipeline shares: Run runs the commit messages since main, the secret scan, and gofmt, go vet, golangci-lint, the tests and the govulncheck scan of the repo's Go code; FormatLint runs a Node repo's format check and lint, TypeCheck its type check, and Audit its npm audit.
package checks

import (
	"fmt"
	"path/filepath"

	"github.com/chooth13-pixel/calendar-notes-ci/commitmsg"
	"github.com/chooth13-pixel/calendar-notes-ci/secretscan"
	"github.com/chooth13-pixel/calendar-notes-ci/toolrun"
)

// Run runs the shared checks in order and returns the first one's error. Gitleaks, golangci-lint and govulncheck come from git config pipeline.gitleaks, pipeline.golangciLint and pipeline.govulncheck, or the PATH.
func Run(r toolrun.Runner) error {
	err := commitmsg.CheckRange(r, "main..HEAD")
	if err != nil {
		return err
	}
	gitleaksPath, err := toolrun.Path(r, "pipeline.gitleaks", "gitleaks")
	if err != nil {
		return err
	}
	err = secretscan.Scan(r, gitleaksPath)
	if err != nil {
		return err
	}
	goroot, err := r.Output("go", "env", "GOROOT")
	if err != nil {
		return err
	}
	unformatted, err := r.Output(filepath.Join(goroot, "bin/gofmt"), "-l", ".")
	if err != nil {
		return err
	}
	if unformatted != "" {
		return fmt.Errorf("these files aren't formatted, run gofmt -w on them:\n%s", unformatted)
	}
	err = r.Run("go", "vet", "./...")
	if err != nil {
		return err
	}
	lintPath, err := toolrun.Path(r, "pipeline.golangciLint", "golangci-lint")
	if err != nil {
		return err
	}
	err = r.Run(lintPath, "run", "./...")
	if err != nil {
		return err
	}
	err = r.Run("go", "test", "./...")
	if err != nil {
		return err
	}
	govulncheckPath, err := toolrun.Path(r, "pipeline.govulncheck", "govulncheck")
	if err != nil {
		return err
	}
	return r.Run(govulncheckPath, "./...")
}
