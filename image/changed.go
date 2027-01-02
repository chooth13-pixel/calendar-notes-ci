package image

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/chooth13-pixel/calendar-notes-ci/registry"
	"github.com/chooth13-pixel/calendar-notes-ci/toolrun"
)

// Changed says whether this commit needs a new version: a "fix(security)" commit came since newestVersion, a version tag such as "v0.3.0", or one of the images no longer builds to the one the registry holds under it. It is always true when newestVersion is empty. When it is true, build the images again with today's date before the push.
func Changed(r toolrun.Runner, newestVersion string, images ...Image) (bool, error) {
	if newestVersion == "" {
		fmt.Println("There is no version yet, so this run makes the first one.")
		return true, nil
	}
	fixed, err := hasSecurityFix(r, newestVersion)
	if err != nil {
		return false, err
	}
	if fixed {
		fmt.Printf("A fix(security) commit came since %s, so this run makes a new version.\n", newestVersion)
		return true, nil
	}
	day, err := versionDay(r, newestVersion)
	if err != nil {
		return false, err
	}
	for _, i := range images {
		// Reason: each day's upgrade step writes its files with new timestamps, so a build with today's date never matches an earlier day's image, even when nothing in it changed.
		err = i.Build(r, day)
		if err != nil {
			return false, err
		}
		same, err := registry.VersionIsImage(r, i.Repository, strings.TrimPrefix(newestVersion, "v"), i.ID(r))
		if err != nil {
			return false, err
		}
		if !same {
			fmt.Printf("%s changed since %s, so this run makes a new version.\n", i.Repository, newestVersion)
			// Reason: the build with today's date takes over the local name, which would leave these builds on the machine without one.
			for _, built := range images {
				built.RemoveBuild(r)
			}
			return true, nil
		}
		fmt.Printf("%s is the same as in %s.\n", i.Repository, newestVersion)
	}
	return false, nil
}

func versionDay(r toolrun.Runner, versionTag string) (string, error) {
	tagged, err := r.Output("git", "for-each-ref", "--format=%(creatordate:unix)", "refs/tags/"+versionTag)
	if err != nil {
		return "", err
	}
	seconds, err := strconv.ParseInt(tagged, 10, 64)
	if err != nil {
		return "", fmt.Errorf("git gave no date for the tag %s: %w", versionTag, err)
	}
	return time.Unix(seconds, 0).UTC().Format(time.DateOnly), nil
}

func hasSecurityFix(r toolrun.Runner, newestVersion string) (bool, error) {
	subjects, err := r.Output("git", "log", "--format=%s", newestVersion+"..HEAD")
	if err != nil {
		return false, err
	}
	for subject := range strings.Lines(subjects) {
		if strings.HasPrefix(subject, "fix(security)") {
			return true, nil
		}
	}
	return false, nil
}
