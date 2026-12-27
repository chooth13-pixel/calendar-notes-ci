package toolrun_test

import (
	"fmt"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun"
	"github.com/chooth13-pixel/calendar-notes-ci/toolrun/toolruntest"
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

func ExamplePath() {
	runner := toolruntest.New()
	runner.Reply("git config --type=path --get pipeline.gitleaks", toolruntest.Reply{Output: "/tools/gitleaks"})

	gitleaks, _ := toolrun.Path(runner, "pipeline.gitleaks", "gitleaks")

	fmt.Println(gitleaks)
	// Output: /tools/gitleaks
}
