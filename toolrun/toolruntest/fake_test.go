package toolruntest

import (
	"slices"
	"testing"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun"
)

var _ toolrun.Runner = (*Fake)(nil)

// GIVEN a fake runner
// WHEN a script runs two tools
// THEN the fake records both calls in order, with their arguments
func TestFakeRecordsCalls(t *testing.T) {
	// Arrange
	fake := New()

	// Act
	_ = fake.Run("go", "vet", "./...")
	_, _ = fake.Output("git", "branch", "--show-current")

	// Assert
	want := []string{"go vet ./...", "git branch --show-current"}
	if got := fake.Calls(); !slices.Equal(got, want) {
		t.Errorf("Calls() = %q, want %q", got, want)
	}
}

// GIVEN a fake runner with the output "test/one" set for "git branch --show-current"
// WHEN a script captures that command's output
// THEN it gets "test/one"
func TestFakeGivesSetOutput(t *testing.T) {
	// Arrange
	fake := New()
	fake.Reply("git branch --show-current", Reply{Output: "test/one"})

	// Act
	got, err := fake.Output("git", "branch", "--show-current")

	// Assert
	if got != "test/one" || err != nil {
		t.Errorf("Output() = %q, %v; want %q, nil", got, err, "test/one")
	}
}

// GIVEN a fake runner with the output "test/one" set for "git branch --show-current"
// AND the exit code 1 set for that same command
// WHEN a script captures the output of "git rev-parse HEAD", which has no reply set
// THEN it gets no output
// AND no error
func TestFakeAnswersUnsetCall(t *testing.T) {
	// Arrange
	fake := New()
	fake.Reply("git branch --show-current", Reply{Output: "test/one", ExitCode: 1})

	// Act
	got, err := fake.Output("git", "rev-parse", "HEAD")

	// Assert
	if got != "" || err != nil {
		t.Errorf("Output() = %q, %v; want \"\", nil", got, err)
	}
}

// GIVEN a fake runner with the output "test/one" and a line break set for "git branch --show-current", as git prints it
// WHEN a script captures that command's output
// THEN it gets "test/one" with no line break, as the real runner gives it
func TestFakeTrimsSetOutput(t *testing.T) {
	// Arrange
	fake := New()
	fake.Reply("git branch --show-current", Reply{Output: "test/one\n"})

	// Act
	got, err := fake.Output("git", "branch", "--show-current")

	// Assert
	if got != "test/one" || err != nil {
		t.Errorf("Output() = %q, %v; want %q, nil", got, err, "test/one")
	}
}
