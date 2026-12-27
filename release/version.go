package release

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun"
)

// NextVersion returns the newest version tag, such as "v1.2.3", or "" when there is none, and the next version without the "v", worked out from the commit types since that tag. The first version is 0.1.0.
func NextVersion(r toolrun.Runner) (newestVersion string, nextVersion string, err error) {
	list, err := r.Output("git", "tag", "--list", "v*", "--sort=-v:refname")
	if err != nil {
		return "", "", err
	}
	newestVersion, _, _ = strings.Cut(list, "\n")
	if newestVersion == "" {
		return "", "0.1.0", nil
	}
	commitSubject, err := r.Output("git", "log", "--format=%s", newestVersion+"..HEAD")
	if err != nil {
		return "", "", err
	}
	commitBodies, err := r.Output("git", "log", "--format=%b", newestVersion+"..HEAD")
	if err != nil {
		return "", "", err
	}
	nextVersion, err = getNextVersion(newestVersion, commitSubject, commitBodies)
	return newestVersion, nextVersion, err
}

func getNextVersion(newestVersion string, commitSubject string, commitBodies string) (string, error) {
	split := strings.Split(strings.TrimPrefix(newestVersion, "v"), ".")
	if len(split) != 3 {
		return "", fmt.Errorf("version tag %q isn't in the form v<major>.<minor>.<patch>", newestVersion)
	}

	commitLines := strings.Split(commitSubject, "\n")

	isBreakingCommitSubject := slices.ContainsFunc(commitLines, func(line string) bool {
		commitType, _, found := strings.Cut(line, ":")
		if found {
			return strings.HasSuffix(commitType, "!")
		}
		return false
	})

	isBreakingCommitBodies := slices.ContainsFunc(strings.Split(commitBodies, "\n"), func(line string) bool {
		return strings.HasPrefix(line, "BREAKING CHANGE:")
	})

	isBreakingCommit := isBreakingCommitSubject || isBreakingCommitBodies

	if isBreakingCommit {
		return majorBump(split)
	}

	if slices.ContainsFunc(commitLines, func(line string) bool {
		return strings.HasPrefix(line, "feat")
	}) {
		return minorBump(split)
	}

	return patchBump(split)
}

func majorBump(split []string) (string, error) {
	major, err := strconv.Atoi(split[0])
	if err != nil {
		return "", err
	}
	split[0] = strconv.Itoa(major + 1)
	split[1] = "0"
	split[2] = "0"
	return strings.Join(split, "."), nil
}

func minorBump(split []string) (string, error) {
	minor, err := strconv.Atoi(split[1])
	if err != nil {
		return "", err
	}
	split[1] = strconv.Itoa(minor + 1)
	split[2] = "0"
	return strings.Join(split, "."), nil
}

func patchBump(split []string) (string, error) {
	patch, err := strconv.Atoi(split[2])
	if err != nil {
		return "", err
	}
	split[2] = strconv.Itoa(patch + 1)
	return strings.Join(split, "."), nil
}
