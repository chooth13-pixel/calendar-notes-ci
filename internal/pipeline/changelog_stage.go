package pipeline

import (
	"github.com/chooth13-pixel/calendar-notes-ci/toolrun"
)

func changelogStage(r toolrun.Runner, newestVersion string, nextVersion string) error {
	gitCliffPath, err := toolPath(r, "pipeline.gitCliff", "git-cliff")
	if err != nil {
		return err
	}
	if nextVersion == "0.1.0" {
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
	err = r.Run("git", "-c", "core.hooksPath=/dev/null", "commit", "--quiet", "-m", "docs: changelog for "+nextVersion)
	if err != nil {
		return err
	}
	return nil
}
