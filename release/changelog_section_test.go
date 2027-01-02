package release

import (
	"os"
	"slices"
	"testing"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun/toolruntest"
)

const mainCommits = "git log --format=%H %s main"

func inRepoWithChangelog(t *testing.T, changelog string) {
	t.Helper()
	t.Chdir(t.TempDir())
	err := os.WriteFile("CHANGELOG.md", []byte(changelog), 0o644)
	if err != nil {
		t.Fatal(err)
	}
}

// GIVEN the changelog's newest section is "web 2.1.0 (2027-01-01)"
// AND git-cliff builds a section with one added feature
// WHEN AddChangelogSection runs with the heading "web 2.2.0 (2027-01-02)"
// THEN the new section is above the older one, under that heading
func TestAddChangelogSectionGoesAboveTheOlderOnes(t *testing.T) {
	// Arrange
	inRepoWithChangelog(t, "# Changelog\n\n## web 2.1.0 (2027-01-01)\n\n### Added\n\n- Sync events\n")
	fake := toolruntest.New()
	fake.Reply(mainCommits, toolruntest.Reply{Output: "abc1234 docs: changelog for web 2.1.0"})
	fake.Reply("git config --type=path --get pipeline.gitCliff", toolruntest.Reply{ExitCode: 1})
	fake.Reply("git-cliff --config cliff.toml --unreleased --tag web 2.2.0 (2027-01-02) abc1234..HEAD", toolruntest.Reply{Output: "## web 2.2.0 (2027-01-02)\n\n### Added\n\n- Show the sync status"})

	// Act
	err := AddChangelogSection(fake, "web 2.2.0 (2027-01-02)", "web 2.2.0")

	// Assert
	if err != nil {
		t.Fatalf("AddChangelogSection() = %v; want nil", err)
	}
	changelog, err := os.ReadFile("CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	want := "# Changelog\n\n## web 2.2.0 (2027-01-02)\n\n### Added\n\n- Show the sync status\n\n## web 2.1.0 (2027-01-01)\n\n### Added\n\n- Sync events\n"
	if string(changelog) != want {
		t.Errorf("CHANGELOG.md =\n%s\nwant\n%s", changelog, want)
	}
}

// GIVEN main's last changelog commit is "abc1234"
// AND main has a later commit, "fed9876"
// WHEN AddChangelogSection runs
// THEN git-cliff builds the section from the commits since "abc1234"
func TestAddChangelogSectionCoversCommitsSinceTheLastChangelog(t *testing.T) {
	// Arrange
	inRepoWithChangelog(t, "# Changelog\n")
	fake := toolruntest.New()
	fake.Reply(mainCommits, toolruntest.Reply{Output: "fed9876 refactor: move the scripts\nabc1234 docs: changelog for 2027-01-01 (bcd2345)"})
	fake.Reply("git config --type=path --get pipeline.gitCliff", toolruntest.Reply{ExitCode: 1})

	// Act
	err := AddChangelogSection(fake, "2027-01-02 (def5678)", "2027-01-02 (def5678)")

	// Assert
	if err != nil {
		t.Fatalf("AddChangelogSection() = %v; want nil", err)
	}
	want := "git-cliff --config cliff.toml --unreleased --tag 2027-01-02 (def5678) abc1234..HEAD"
	if !slices.Contains(fake.Calls(), want) {
		t.Errorf("Calls() = %q; want a call to %s", fake.Calls(), want)
	}
}

// GIVEN a repo with a changelog
// WHEN AddChangelogSection runs with the heading "web 2.2.0 (2027-01-02)" and the name "web 2.2.0"
// THEN it commits the changelog as "docs: changelog for web 2.2.0", with the git hooks off
func TestAddChangelogSectionCommitsUnderTheGivenName(t *testing.T) {
	// Arrange
	inRepoWithChangelog(t, "# Changelog\n")
	fake := toolruntest.New()
	fake.Reply("git config --type=path --get pipeline.gitCliff", toolruntest.Reply{ExitCode: 1})

	// Act
	err := AddChangelogSection(fake, "web 2.2.0 (2027-01-02)", "web 2.2.0")

	// Assert
	if err != nil {
		t.Fatalf("AddChangelogSection() = %v; want nil", err)
	}
	want := "git -c core.hooksPath=/dev/null commit --quiet -m docs: changelog for web 2.2.0"
	if !slices.Contains(fake.Calls(), want) {
		t.Errorf("Calls() = %q; want a call to %s", fake.Calls(), want)
	}
}
