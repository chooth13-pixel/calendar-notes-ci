// Package image builds a pipeline's image, pushes it to the local registry under its version, and hands that version to calendar-notes-gitops's pin program.
package image

import (
	"fmt"
	"strings"

	"github.com/chooth13-pixel/calendar-notes-ci/registry"
	"github.com/chooth13-pixel/calendar-notes-ci/toolrun"
)

// ReusedImage ends a hand-off image line when the registry already held the build, so gitops's cleanup removes only the version's name, not the shared image.
const ReusedImage = "Existing image reused (no cleanup needed)"

// Image is one image a pipeline builds, such as Image{Repository: "calendar-notes-api"}. Dockerfile is the file it is built from, the repo's Dockerfile when empty.
type Image struct {
	Repository string
	Dockerfile string
}

// BuildName is the local name of the latest build, such as "calendar-notes-api:build".
func (i Image) BuildName() string {
	return i.Repository + ":build"
}

// Pushed is the name a version is pushed under, such as "localhost:5001/calendar-notes-api:0.3.0".
func (i Image) Pushed(version string) string {
	return registry.Address + "/" + i.Repository + ":" + version
}

// Build builds the image from the repo's top folder. today is the UTC date, such as "2026-12-27", which makes the build upgrade its base packages once a day.
func (i Image) Build(r toolrun.Runner, today string) error {
	// Reason: without "--provenance=false", the build record holds the build time, so every build gets its own fingerprint, and removing a version from the registry would leave its image and layers behind.
	// Reason: "--pull" and UPGRADE_DAY bring in package fixes, which Docker's reuse of the old base and upgrade step would otherwise keep out.
	args := []string{"build", "--provenance=false", "--pull", "--build-arg", "UPGRADE_DAY=" + today}
	if i.Dockerfile != "" {
		args = append(args, "-f", i.Dockerfile)
	}
	return r.Run("docker", append(args, "-t", i.BuildName(), ".")...)
}

// ID is the local image ID of the latest build, empty when there is none.
func (i Image) ID(r toolrun.Runner) string {
	id, _ := r.Output("docker", "image", "inspect", "--format", "{{.Id}}", i.BuildName())
	return id
}

// InRegistry says whether the registry already holds the latest build, under any version. Ask before the push, as after it the registry always holds the build.
func (i Image) InRegistry(r toolrun.Runner) (bool, error) {
	id := i.ID(r)
	// Reason: both are asked, because the local image ID is the settings blob's fingerprint, or with Docker's containerd image store the manifest's.
	answers := registry.StatusCode(r, i.Repository, "blobs", id) + " " + registry.StatusCode(r, i.Repository, "manifests", id)
	var known bool
	switch {
	case strings.Contains(answers, "200"):
		known = true
	case answers == "404 404":
		known = false
	default:
		return false, fmt.Errorf("the registry could not say whether it holds %s (answers: %s)", i.Repository, answers)
	}
	fmt.Printf("%s already in the registry: %t\n", i.Repository, known)
	return known, nil
}

// Push pushes the latest build under version, and stops when the registry already has that version, as a version is never reused.
func (i Image) Push(r toolrun.Runner, version string) error {
	if registry.HasVersion(r, i.Repository, version) {
		return fmt.Errorf("the registry already has %s version %s. A version is never reused", i.Repository, version)
	}
	pushed := i.Pushed(version)
	err := r.Run("docker", "tag", i.BuildName(), pushed)
	if err != nil {
		return err
	}
	err = r.Run("docker", "push", pushed)
	if err != nil {
		_, _ = r.Output("docker", "image", "rm", pushed)
	}
	return err
}

// KeepLatest removes the pushed version's local name and the build before this run's, previous, so only the latest build stays on the machine.
func (i Image) KeepLatest(r toolrun.Runner, version string, previous string) {
	pushed := i.Pushed(version)
	if _, err := r.Output("docker", "image", "rm", pushed); err != nil {
		fmt.Printf("The local name %s stays.\n", pushed)
	}
	if previous != "" && previous != i.ID(r) {
		_, _ = r.Output("docker", "image", "rm", previous)
	}
}

// RemoveBuild removes the latest build, for a failed run whose build was never handed off, as it belongs to no test version.
func (i Image) RemoveBuild(r toolrun.Runner) {
	_, _ = r.Output("docker", "image", "rm", i.BuildName())
}

// Line is one image's line in the hand-off note, such as "Db image: sha256:4f1c... (for cleanup purpose)". known says whether the registry already held the build.
func Line(label string, fingerprint string, known bool) string {
	if known {
		return label + ": " + ReusedImage
	}
	return label + ": " + fingerprint + " (for cleanup purpose)"
}

// Pin runs calendar-notes-gitops's pin program in the folder gitopsRepo, such as with "--check", or with the app, version, fingerprint and hand-off note. Its error means no pin was made or gitops's run failed.
func Pin(r toolrun.Runner, gitopsRepo string, args ...string) error {
	return r.Run("go", append([]string{"-C", gitopsRepo, "run", "./scripts/cmd/pin"}, args...)...)
}

// TestPipeline runs calendar-notes-gitops's test pipeline in the folder gitopsRepo, for a run that makes no release set: with no args on the versions its main pins, or with the app, version, fingerprint and hand-off note of a new version to pin. Its error means the run failed or never started.
func TestPipeline(r toolrun.Runner, gitopsRepo string, args ...string) error {
	return r.Run("go", append([]string{"-C", gitopsRepo, "run", "./scripts/cmd/test-pipeline"}, args...)...)
}
