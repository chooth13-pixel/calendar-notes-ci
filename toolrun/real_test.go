package toolrun

import (
	"bytes"
	"strings"
	"testing"
)

var _ Runner = Real{}

// GIVEN the real runner
// WHEN a script captures the output of "git --version"
// THEN it gets git's version line
// AND no line break at its end
func TestRealGivesOutput(t *testing.T) {
	// Arrange
	runner := Real{}

	// Act
	got, err := runner.Output("git", "--version")

	// Assert
	if !strings.HasPrefix(got, "git version ") || strings.HasSuffix(got, "\n") || err != nil {
		t.Errorf("Output() = %q, %v; want git's version line with no line break, nil", got, err)
	}
}

// GIVEN the real runner, showing output in a buffer
// WHEN a script runs "git --version"
// THEN git's version line shows in that buffer
func TestRealShowsOutput(t *testing.T) {
	// Arrange
	var shown bytes.Buffer
	runner := Real{Stdout: &shown}

	// Act
	err := runner.Run("git", "--version")

	// Assert
	if !strings.HasPrefix(shown.String(), "git version ") || err != nil {
		t.Errorf("Run() showed %q, %v; want git's version line, nil", shown.String(), err)
	}
}
