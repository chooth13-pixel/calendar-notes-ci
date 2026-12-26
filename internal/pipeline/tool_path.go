package pipeline

import (
	"errors"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun"
)

func toolPath(r toolrun.Runner, setting string, name string) (string, error) {
	path, err := r.Output("git", "config", "--type=path", "--get", setting)
	var exitErr *toolrun.ExitError
	// Reason: git config exits with code 1 when the setting is missing, which means the tool is taken from the PATH.
	if errors.As(err, &exitErr) && exitErr.Code == 1 {
		return name, nil
	}
	if err != nil {
		return "", err
	}
	if path == "" {
		return name, nil
	}
	return path, nil
}
