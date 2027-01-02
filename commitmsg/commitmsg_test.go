package commitmsg_test

import (
	"strings"
	"testing"

	"github.com/chooth13-pixel/calendar-notes-ci/commitmsg"
	"github.com/chooth13-pixel/calendar-notes-ci/toolrun/toolruntest"
)

// GIVEN the range main..HEAD holds one commit, "feat: add the week view"
// WHEN the commit message check runs on main..HEAD
// THEN it passes
func TestCheckRangePassesTypeAndSummary(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	fake.Reply("git log --format=%h %s main..HEAD", toolruntest.Reply{Output: "abc1234 feat: add the week view"})

	// Act
	err := commitmsg.CheckRange(fake, "main..HEAD")

	// Assert
	if err != nil {
		t.Errorf("CheckRange() = %v; want nil", err)
	}
}

// GIVEN the range main..HEAD holds the commit "feat: add the week view"
// AND it holds the commit "Fix stuff", which has no type
// WHEN the commit message check runs on main..HEAD
// THEN it fails
// AND it names the commit "def5678 Fix stuff"
func TestCheckRangeRefusesNoType(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	fake.Reply("git log --format=%h %s main..HEAD", toolruntest.Reply{Output: "abc1234 feat: add the week view\ndef5678 Fix stuff"})

	// Act
	err := commitmsg.CheckRange(fake, "main..HEAD")

	// Assert
	if err == nil || !strings.Contains(err.Error(), "def5678 Fix stuff") {
		t.Errorf("CheckRange() = %v; want an error naming \"def5678 Fix stuff\"", err)
	}
}

// GIVEN the range main..HEAD holds one commit, "fix(security): escape event titles"
// WHEN the commit message check runs on main..HEAD
// THEN it passes
func TestCheckRangePassesScope(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	fake.Reply("git log --format=%h %s main..HEAD", toolruntest.Reply{Output: "abc1234 fix(security): escape event titles"})

	// Act
	err := commitmsg.CheckRange(fake, "main..HEAD")

	// Assert
	if err != nil {
		t.Errorf("CheckRange() = %v; want nil", err)
	}
}

// GIVEN the range main..HEAD holds one commit, "feat!: drop the old storage layout"
// WHEN the commit message check runs on main..HEAD
// THEN it passes
func TestCheckRangePassesBreakingChange(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	fake.Reply("git log --format=%h %s main..HEAD", toolruntest.Reply{Output: "abc1234 feat!: drop the old storage layout"})

	// Act
	err := commitmsg.CheckRange(fake, "main..HEAD")

	// Assert
	if err != nil {
		t.Errorf("CheckRange() = %v; want nil", err)
	}
}

// GIVEN the range main..HEAD holds one commit, "Merge branch 'dev' into test/one"
// WHEN the commit message check runs on main..HEAD
// THEN it passes
func TestCheckRangePassesMerge(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	fake.Reply("git log --format=%h %s main..HEAD", toolruntest.Reply{Output: "abc1234 Merge branch 'dev' into test/one"})

	// Act
	err := commitmsg.CheckRange(fake, "main..HEAD")

	// Assert
	if err != nil {
		t.Errorf("CheckRange() = %v; want nil", err)
	}
}

// GIVEN the range v0.1.0..HEAD holds the commits "feat: add the week view" and "Fix stuff"
// WHEN the commit message check runs on v0.1.0..HEAD
// THEN it reads the commits in v0.1.0..HEAD
// AND it names the commit "def5678 Fix stuff"
func TestCheckRangeReadsGivenRange(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	fake.Reply("git log --format=%h %s v0.1.0..HEAD", toolruntest.Reply{Output: "abc1234 feat: add the week view\ndef5678 Fix stuff"})

	// Act
	err := commitmsg.CheckRange(fake, "v0.1.0..HEAD")

	// Assert
	if err == nil || !strings.Contains(err.Error(), "def5678 Fix stuff") {
		t.Errorf("CheckRange() = %v; want an error naming \"def5678 Fix stuff\"", err)
	}
}

// GIVEN a commit message file opens with git's "#" comment lines and a blank line
// AND its subject is "feat: add the week view"
// WHEN the commit message check runs on the message
// THEN it passes
func TestCheckMessagePassesTypeAndSummary(t *testing.T) {
	// Arrange
	message := "# Please enter the commit message for your changes.\n\nfeat: add the week view\n\nThe week starts on Monday.\n"

	// Act
	err := commitmsg.CheckMessage(message)

	// Assert
	if err != nil {
		t.Errorf("CheckMessage() = %v; want nil", err)
	}
}
