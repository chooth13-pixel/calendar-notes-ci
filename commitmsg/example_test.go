package commitmsg_test

import (
	"fmt"

	"github.com/chooth13-pixel/calendar-notes-ci/commitmsg"
	"github.com/chooth13-pixel/calendar-notes-ci/toolrun/toolruntest"
)

func ExampleCheckRange() {
	runner := toolruntest.New()
	runner.Reply("git log --format=%h %s main..HEAD", toolruntest.Reply{Output: "abc1234 feat: add the week view\ndef5678 Fix stuff"})

	err := commitmsg.CheckRange(runner, "main..HEAD")

	fmt.Println(err)
	// Output:
	// these commits have no type in their message:
	// def5678 Fix stuff
	// Reword each one: start it with a type and a short summary, such as "feat: add the week view" or "fix(security): escape event titles". Types: feat, fix, docs, test, refactor, perf, ci, chore, build, style and revert
}

func ExampleCheckMessage() {
	err := commitmsg.CheckMessage("Fix stuff\n")

	fmt.Println(err)
	// Output:
	// the commit message "Fix stuff" has no type: start it with a type and a short summary, such as "feat: add the week view" or "fix(security): escape event titles". Types: feat, fix, docs, test, refactor, perf, ci, chore, build, style and revert
}
