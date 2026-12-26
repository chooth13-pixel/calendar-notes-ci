package main

import (
	"fmt"
	"os"

	"github.com/chooth13-pixel/calendar-notes-ci/internal/pipeline"
	"github.com/chooth13-pixel/calendar-notes-ci/toolrun"
)

func main() {
	if err := pipeline.Run(toolrun.Real{}); err != nil {
		fmt.Fprintln(os.Stderr, "FAILED:", err)
		os.Exit(1)
	}
}
