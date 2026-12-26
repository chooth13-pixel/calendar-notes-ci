package pipeline

import (
	"testing"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun/toolruntest"
)

// GIVEN the latest version tag is "v1.2.3"
// AND the only commit since then is "fix: trim the tool output"
// WHEN the version stage runs
// THEN the next version is 1.2.4
func TestVersionStageGivesNextPatchForFix(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	fake.Reply("git tag --list v* --sort=-v:refname", toolruntest.Reply{Output: "v1.2.3\nv1.2.2\nv1.1.0"})
	fake.Reply("git log --format=%s v1.2.3..HEAD", toolruntest.Reply{Output: "fix: trim the tool output"})

	// Act
	newest, next, err := versionStage(fake)

	// Assert
	if newest != "v1.2.3" || next != "1.2.4" || err != nil {
		t.Errorf("versionStage() = %q, %q, %v; want \"v1.2.3\", \"1.2.4\", nil", newest, next, err)
	}
}

// GIVEN the latest version tag is "v1.2.3"
// AND the commits since then are "fix: trim the tool output" and, before it, "feat: add the changelog"
// WHEN the version stage runs
// THEN the next version is 1.3.0
func TestVersionStageGivesNextMinorForFeat(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	fake.Reply("git tag --list v* --sort=-v:refname", toolruntest.Reply{Output: "v1.2.3\nv1.2.2\nv1.1.0"})
	fake.Reply("git log --format=%s v1.2.3..HEAD", toolruntest.Reply{Output: "fix: trim the tool output\nfeat: add the changelog"})

	// Act
	_, next, err := versionStage(fake)

	// Assert
	if next != "1.3.0" || err != nil {
		t.Errorf("versionStage() next = %q, %v; want \"1.3.0\", nil", next, err)
	}
}

// GIVEN the latest version tag is "v1.2.3"
// AND the commits since then are "fix: trim the tool output" and, before it, "feat!: rename the runner's methods"
// WHEN the version stage runs
// THEN the next version is 2.0.0
func TestVersionStageGivesNextMajorForBreakingSubject(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	fake.Reply("git tag --list v* --sort=-v:refname", toolruntest.Reply{Output: "v1.2.3\nv1.2.2\nv1.1.0"})
	fake.Reply("git log --format=%s v1.2.3..HEAD", toolruntest.Reply{Output: "fix: trim the tool output\nfeat!: rename the runner's methods"})

	// Act
	_, next, err := versionStage(fake)

	// Assert
	if next != "2.0.0" || err != nil {
		t.Errorf("versionStage() next = %q, %v; want \"2.0.0\", nil", next, err)
	}
}

// GIVEN the latest version tag is "v1.2.3"
// AND the only commit since then is "feat: rename the runner's methods"
// AND its body has the line "BREAKING CHANGE: Output is now Capture"
// WHEN the version stage runs
// THEN the next version is 2.0.0
func TestVersionStageGivesNextMajorForBreakingBody(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	fake.Reply("git tag --list v* --sort=-v:refname", toolruntest.Reply{Output: "v1.2.3\nv1.2.2\nv1.1.0"})
	fake.Reply("git log --format=%s v1.2.3..HEAD", toolruntest.Reply{Output: "feat: rename the runner's methods"})
	fake.Reply("git log --format=%b v1.2.3..HEAD", toolruntest.Reply{Output: "Scripts call Capture now.\n\nBREAKING CHANGE: Output is now Capture"})

	// Act
	_, next, err := versionStage(fake)

	// Assert
	if next != "2.0.0" || err != nil {
		t.Errorf("versionStage() next = %q, %v; want \"2.0.0\", nil", next, err)
	}
}

// GIVEN the repo has no version tag yet
// WHEN the version stage runs
// THEN the next version is 0.1.0
// AND there is no latest version
func TestVersionStageGivesFirstVersion(t *testing.T) {
	// Arrange
	fake := toolruntest.New()

	// Act
	newest, next, err := versionStage(fake)

	// Assert
	if newest != "" || next != "0.1.0" || err != nil {
		t.Errorf("versionStage() = %q, %q, %v; want \"\", \"0.1.0\", nil", newest, next, err)
	}
}
