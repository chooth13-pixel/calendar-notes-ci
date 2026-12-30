// Package stage runs a script's stages and steps, printing a header for each, and a FAILED line that names the stage and step where a run stops.
package stage

import (
	"errors"
	"fmt"
	"time"
)

// ErrEnd ends a run early without failing it, such as when a promotion is not confirmed.
var ErrEnd = errors.New("the run ends here")

// ErrStopped is the error of a step during which the run was stopped, such as with Ctrl-C.
var ErrStopped = errors.New("the run was stopped")

// Step is one named step of a stage. Do prints what it finds and returns an error that says why the run must stop.
type Step struct {
	Name string
	Do   func() error
}

// Runner runs stages. Stops is the sentence the FAILED line ends with, such as "The promotion stops here.". Timed adds a PASSED line with the stage's time after each stage that passes. Stopped, when set, says whether the run was stopped, such as with Ctrl-C.
type Runner struct {
	Stops   string
	Timed   bool
	Stopped func() bool
}

// Stage runs each step in turn and stops at the first error, which it prints with the FAILED line and returns. A step's ErrEnd is returned without a FAILED line.
func (r Runner) Stage(name string, steps ...Step) error {
	start := time.Now()
	fmt.Printf("\n=== %s\n", name)
	for _, step := range steps {
		fmt.Printf("\n--- %s\n", step.Name)
		err := step.Do()
		// Reason: a stopped tool's error can be ignored inside a step, so the run is checked after every step, and stops there.
		if r.Stopped != nil && r.Stopped() {
			err = errors.Join(err, ErrStopped)
		}
		if errors.Is(err, ErrEnd) {
			return err
		}
		if err != nil {
			fmt.Println(err)
			fmt.Printf("\nFAILED: %s, at \"%s\". %s\n", name, step.Name, r.Stops)
			return err
		}
	}
	if r.Timed {
		fmt.Printf("\nPASSED: %s (%ds)\n", name, int(time.Since(start).Seconds()))
	}
	return nil
}
