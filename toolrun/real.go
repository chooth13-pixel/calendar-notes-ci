package toolrun

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
)

// Real shows the output of Run in Stdout, or in the terminal when it is nil; error output always shows in the terminal.
type Real struct {
	Stdout io.Writer
}

func (r Real) Run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = r.Stdout
	if cmd.Stdout == nil {
		cmd.Stdout = os.Stdout
	}
	cmd.Stderr = os.Stderr
	return exitError(name, args, cmd.Run())
}

func (r Real) Output(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), exitError(name, args, err)
}

func exitError(name string, args []string, err error) error {
	var goErr *exec.ExitError
	if !errors.As(err, &goErr) {
		return err
	}
	return &ExitError{
		Command: strings.Join(append([]string{name}, args...), " "),
		Code:    goErr.ExitCode(),
	}
}
