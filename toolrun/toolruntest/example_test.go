package toolruntest_test

import (
	"fmt"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun/toolruntest"
)

func ExampleFake() {
	fake := toolruntest.New()

	_ = fake.Run("go", "vet", "./...")
	_, _ = fake.Output("git", "branch", "--show-current")

	fmt.Printf("%q\n", fake.Calls())
	// Output: ["go vet ./..." "git branch --show-current"]
}

func ExampleFake_Reply() {
	fake := toolruntest.New()
	fake.Reply("git branch --show-current", toolruntest.Reply{Output: "test/one"})

	branch, _ := fake.Output("git", "branch", "--show-current")

	fmt.Println(branch)
	// Output: test/one
}
