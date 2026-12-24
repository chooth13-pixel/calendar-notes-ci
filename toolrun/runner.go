// Package toolrun is the one way scripts call other tools, so tests can swap in the fake from toolruntest.
package toolrun

import "fmt"

type Runner interface {
	Run(name string, args ...string) error
	// Output returns the tool's output trimmed of surrounding blank space.
	Output(name string, args ...string) (string, error)
}

// ExitError is the error for a tool that exits with a code other than 0.
type ExitError struct {
	Command string
	Code    int
}

func (e *ExitError) Error() string {
	return fmt.Sprintf("%s exited with code %d", e.Command, e.Code)
}
