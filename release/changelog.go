package release

import "github.com/chooth13-pixel/calendar-notes-ci/toolrun"

// AddChangelog adds nextVersion's section to CHANGELOG.md with git-cliff and the repo's cliff.toml, from the commits since newestVersion, or every commit when newestVersion is empty, and commits it with the git hooks off. Git-cliff comes from git config pipeline.gitCliff, or the PATH.
func AddChangelog(r toolrun.Runner, newestVersion string, nextVersion string) error {
	gitCliffPath, err := toolrun.Path(r, "pipeline.gitCliff", "git-cliff")
	if err != nil {
		return err
	}
	if newestVersion == "" {
		err = r.Run(gitCliffPath, "--config", "cliff.toml", "--unreleased", "--tag", "v"+nextVersion, "--prepend", "CHANGELOG.md")
	} else {
		err = r.Run(gitCliffPath, "--config", "cliff.toml", "--unreleased", "--tag", "v"+nextVersion, "--prepend", "CHANGELOG.md", newestVersion+"..HEAD")
	}
	if err != nil {
		return err
	}
	err = r.Run("git", "add", "CHANGELOG.md")
	if err != nil {
		return err
	}
	return r.Run("git", "-c", "core.hooksPath=/dev/null", "commit", "--quiet", "-m", "docs: changelog for "+nextVersion)
}
