// Use it as: go run github.com/chooth13-pixel/calendar-notes-ci/cmd/commit-msg <file holding the message>, from a repo's commit-msg hook.
package main

import (
	"fmt"
	"os"

	"github.com/chooth13-pixel/calendar-notes-ci/commitmsg"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Use it as: go run github.com/chooth13-pixel/calendar-notes-ci/cmd/commit-msg <file holding the message>")
		os.Exit(2)
	}
	message, err := os.ReadFile(os.Args[1])
	if err == nil {
		err = commitmsg.CheckMessage(string(message))
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
