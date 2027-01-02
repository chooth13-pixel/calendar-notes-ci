package image

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/chooth13-pixel/calendar-notes-ci/registry"
	"github.com/chooth13-pixel/calendar-notes-ci/toolrun"
)

// UpdatesDue says whether to look for package updates before this run's own change: newestVersion, a version tag such as "v0.3.0", was made before today, the UTC date. It is false when newestVersion is empty, or when a "fix(security)" commit came since, as that run takes the newest packages itself. Ask on the test branch, before switching to main.
func UpdatesDue(r toolrun.Runner, newestVersion string, today string) (bool, error) {
	if newestVersion == "" {
		fmt.Println("There is no version yet, so there are no packages to update.")
		return false, nil
	}
	day, err := versionDay(r, newestVersion)
	if err != nil {
		return false, err
	}
	if day == today {
		fmt.Printf("%s was made today, so it has today's packages.\n", newestVersion)
		return false, nil
	}
	fixed, err := hasSecurityFix(r, newestVersion)
	if err != nil {
		return false, err
	}
	if fixed {
		fmt.Printf("A fix(security) commit came since %s, so this run takes the newest packages itself.\n", newestVersion)
		return false, nil
	}
	return true, nil
}

// HasUpdates says whether building the code in the folder, which must be main's, would bring a newer base image or other system packages than newestVersion, a version tag such as "v0.3.0", has. today is the UTC date, such as "2026-12-27". It leaves no build on the machine. Trivy comes from git config pipeline.trivy, or the PATH.
func (i Image) HasUpdates(r toolrun.Runner, newestVersion string, today string) (bool, error) {
	version := strings.TrimPrefix(newestVersion, "v")
	// Reason: the build takes over the local name, which would leave the build before it on the machine without one.
	i.RemoveBuild(r)
	defer i.RemoveBuild(r)
	err := i.Build(r, today)
	if err != nil {
		return false, err
	}
	// Reason: Node.js comes in its base image and not as a system package, so only the NODE_VERSION that image sets shows a newer one; the images' fingerprints can't, as they differ whenever Docker runs the upgrade step again.
	releasedEnv, err := registry.Env(r, i.Repository, version)
	if err != nil {
		return false, err
	}
	currentEnv, err := i.env(r)
	if err != nil {
		return false, err
	}
	if !slices.Equal(releasedEnv, currentEnv) {
		fmt.Printf("%s has a newer base image than %s.\n", i.Repository, newestVersion)
		return true, nil
	}
	trivy, err := toolrun.Path(r, "pipeline.trivy", "trivy")
	if err != nil {
		return false, err
	}
	released, err := systemPackages(r, trivy, "remote", i.Pushed(version))
	if err != nil {
		return false, err
	}
	current, err := systemPackages(r, trivy, "docker", i.BuildName())
	if err != nil {
		return false, err
	}
	if slices.Equal(released, current) {
		fmt.Printf("%s has the same system packages as %s.\n", i.Repository, newestVersion)
		return false, nil
	}
	fmt.Printf("%s has other system packages than %s:\n", i.Repository, newestVersion)
	for _, p := range current {
		if !slices.Contains(released, p) {
			fmt.Println("  " + p)
		}
	}
	return true, nil
}

func systemPackages(r toolrun.Runner, trivy string, source string, name string) ([]string, error) {
	out, err := r.Output(trivy, "image", "--quiet", "--image-src", source, "--pkg-types", "os", "--format", "cyclonedx", name)
	if err != nil {
		return nil, fmt.Errorf("trivy could not list the system packages of %s: %w", name, err)
	}
	var list struct {
		Components []struct {
			Type    string `json:"type"`
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"components"`
	}
	err = json.Unmarshal([]byte(out), &list)
	if err != nil {
		return nil, fmt.Errorf("reading the system packages of %s: %w", name, err)
	}
	var packages []string
	for _, c := range list.Components {
		if c.Type == "library" {
			packages = append(packages, c.Name+" "+c.Version)
		}
	}
	slices.Sort(packages)
	return packages, nil
}

func (i Image) env(r toolrun.Runner) ([]string, error) {
	out, err := r.Output("docker", "image", "inspect", "--format", "{{json .Config.Env}}", i.BuildName())
	if err != nil {
		return nil, err
	}
	var env []string
	err = json.Unmarshal([]byte(out), &env)
	return env, err
}
