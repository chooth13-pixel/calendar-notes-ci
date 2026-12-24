package toolrun_test

import (
	"fmt"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun"
)

func ExampleReal_Output() {
	runner := toolrun.Real{}

	branch, _ := runner.Output("echo", "  test/one  ")

	fmt.Printf("%q\n", branch)
	// Output: "test/one"
}

func ExampleReal_Run() {
	runner := toolrun.Real{}

	_ = runner.Run("echo", "go vet passed")

	// Output: go vet passed
}
