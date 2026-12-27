package pipeline

import (
	"fmt"
	"path/filepath"

	"github.com/chooth13-pixel/calendar-notes-ci/commitmsg"
	"github.com/chooth13-pixel/calendar-notes-ci/secretscan"
	"github.com/chooth13-pixel/calendar-notes-ci/toolrun"
)

func checkStage(r toolrun.Runner) error {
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
	return nil
}
