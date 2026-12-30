package stage_test

import (
	"errors"
	"fmt"

	"github.com/chooth13-pixel/calendar-notes-ci/stage"
)

func Example() {
	stages := stage.Runner{Stops: "The run stops here."}

	err := stages.Stage("Stage 1: checks",
		stage.Step{
			Name: "Check the format",
			Do:   func() error { return nil },
		},
		stage.Step{
			Name: "Run the tests",
			Do:   func() error { return errors.New("2 tests failed") },
		},
	)

	fmt.Println(err != nil)
	// Output:
	// === Stage 1: checks
	//
	// --- Check the format
	//
	// --- Run the tests
	// 2 tests failed
	//
	// FAILED: Stage 1: checks, at "Run the tests". The run stops here.
	// true
}
