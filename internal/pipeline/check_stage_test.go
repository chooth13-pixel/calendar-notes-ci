package pipeline

import (
	"slices"
	"testing"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun/toolruntest"
)

// GIVEN the pinned Go toolchain lives in "/go-root"
// AND the git config setting pipeline.golangciLint is missing, so golangci-lint comes from the PATH
// WHEN the check stage runs
// THEN it runs gofmt
// AND it runs go vet
// AND it runs golangci-lint
// AND it runs the tests
func TestCheckStageRunsChecks(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	fake.Reply("go env GOROOT", toolruntest.Reply{Output: "/go-root"})
	fake.Reply("git config --type=path --get pipeline.golangciLint", toolruntest.Reply{ExitCode: 1})

	// Act
	_ = checkStage(fake)

	// Assert
	want := []string{
		"/go-root/bin/gofmt -l .",
		"go vet ./...",
		"golangci-lint run ./...",
		"go test ./...",
	}
	calls := slices.DeleteFunc(slices.Clone(fake.Calls()), func(call string) bool {
		return !slices.Contains(want, call)
	})
	if !slices.Equal(calls, want) {
		t.Errorf("Calls() = %q; want %q in that order", fake.Calls(), want)
	}
}
