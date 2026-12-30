package stage

import (
	"io"
	"os"
	"slices"
	"strings"
	"testing"
)

func captureOutput(t *testing.T, do func()) string {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = writer
	do()
	os.Stdout = stdout
	_ = writer.Close()
	out, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// GIVEN a stage "Checks" with the steps "First" and "Second"
// WHEN the stage runs
// THEN it passes
// AND it runs both steps in order, each after its header, under the stage's header
func TestStageRunsEachStepUnderItsHeader(t *testing.T) {
	// Arrange
	var ran []string
	step := func(name string) Step {
		return Step{Name: name, Do: func() error {
			ran = append(ran, name)
			return nil
		}}
	}
	runner := Runner{Stops: "The run stops here."}
	var err error

	// Act
	out := captureOutput(t, func() { err = runner.Stage("Checks", step("First"), step("Second")) })

	// Assert
	if err != nil {
		t.Fatalf("Stage() = %v; want nil", err)
	}
	if !slices.Equal(ran, []string{"First", "Second"}) {
		t.Errorf("steps ran = %q; want [First Second]", ran)
	}
	want := "\n=== Checks\n\n--- First\n\n--- Second\n"
	if out != want {
		t.Errorf("output = %q; want %q", out, want)
	}
}

// GIVEN a timed runner
// AND a stage "Build" with one step
// WHEN the stage runs
// THEN it passes
// AND it ends with a PASSED line that names the stage and its time
func TestStageEndsATimedStageWithAPassedLine(t *testing.T) {
	// Arrange
	runner := Runner{Stops: "The run stops here.", Timed: true}
	var err error

	// Act
	out := captureOutput(t, func() { err = runner.Stage("Build", Step{Name: "Only", Do: func() error { return nil }}) })

	// Assert
	if err != nil {
		t.Fatalf("Stage() = %v; want nil", err)
	}
	if !strings.HasSuffix(out, "\nPASSED: Build (0s)\n") {
		t.Errorf("output = %q; want it to end with the PASSED line", out)
	}
}
