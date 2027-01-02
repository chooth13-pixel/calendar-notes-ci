package image

import (
	"slices"
	"testing"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun/toolruntest"
)

const (
	tagDate          = "git for-each-ref --format=%(creatordate:unix) refs/tags/v0.3.0"
	buildEnv         = "docker image inspect --format {{json .Config.Env}} calendar-notes-api:build"
	releasedEnv      = "curl -sf http://localhost:5001/v2/calendar-notes-api/blobs/sha256:bbb"
	registryManifest = "curl -sf -H " + accept + " http://localhost:5001/v2/calendar-notes-api/manifests/0.3.0"
	releasedPackages = "trivy image --quiet --image-src remote --pkg-types os --format cyclonedx localhost:5001/calendar-notes-api:0.3.0"
	todaysPackages   = "trivy image --quiet --image-src docker --pkg-types os --format cyclonedx calendar-notes-api:build"
)

func newUpdatesFake() *toolruntest.Fake {
	fake := toolruntest.New()
	fake.Reply(tagDate, toolruntest.Reply{Output: "1798502400"})
	fake.Reply(buildEnv, toolruntest.Reply{Output: `["NODE_VERSION=24.1.0"]`})
	fake.Reply(registryManifest, toolruntest.Reply{Output: `{"config":{"digest":"sha256:bbb"}}`})
	fake.Reply(releasedEnv, toolruntest.Reply{Output: `{"config":{"Env":["NODE_VERSION=24.1.0"]}}`})
	fake.Reply(releasedPackages, toolruntest.Reply{Output: `{"components":[{"type":"operating-system","name":"alpine","version":"3.25.1"},{"type":"library","name":"musl","version":"1.2.6-r7"},{"type":"library","name":"zlib","version":"1.4-r0"}]}`})
	return fake
}

// GIVEN version "v0.3.0" was tagged on 2026-12-29, UTC
// AND the only commit since then is "feat: list every event"
// WHEN a run on 2026-12-30 asks whether to look for package updates
// THEN it is told to
func TestUpdatesDueIsTrueOnANewDay(t *testing.T) {
	// Arrange
	fake := newUpdatesFake()
	fake.Reply("git log --format=%s v0.3.0..HEAD", toolruntest.Reply{Output: "feat: list every event"})

	// Act
	due, err := UpdatesDue(fake, "v0.3.0", "2026-12-30")

	// Assert
	if !due || err != nil {
		t.Errorf("UpdatesDue() = %t, %v; want true, nil", due, err)
	}
}

// GIVEN version "v0.3.0" was tagged on 2026-12-29, UTC
// WHEN a run on 2026-12-29 asks whether to look for package updates
// THEN it is told not to
func TestUpdatesDueIsFalseOnTheNewestVersionsDay(t *testing.T) {
	// Arrange
	fake := newUpdatesFake()

	// Act
	due, err := UpdatesDue(fake, "v0.3.0", "2026-12-29")

	// Assert
	if due || err != nil {
		t.Errorf("UpdatesDue() = %t, %v; want false, nil", due, err)
	}
}

// Reason: an empty fix(security) commit made by hand would otherwise give two releases of the same packages.
// GIVEN version "v0.3.0" was tagged on 2026-12-29, UTC
// AND the only commit since then is "fix(security): take the newest system packages"
// WHEN a run on 2026-12-30 asks whether to look for package updates
// THEN it is told not to
func TestUpdatesDueIsFalseForASecurityFix(t *testing.T) {
	// Arrange
	fake := newUpdatesFake()
	fake.Reply("git log --format=%s v0.3.0..HEAD", toolruntest.Reply{Output: "fix(security): take the newest system packages"})

	// Act
	due, err := UpdatesDue(fake, "v0.3.0", "2026-12-30")

	// Assert
	if due || err != nil {
		t.Errorf("UpdatesDue() = %t, %v; want false, nil", due, err)
	}
}

// GIVEN the build with today's date has the base image of version "v0.3.0"
// AND that version has musl 1.2.6-r7
// AND the build has musl 1.2.6-r8
// WHEN the image is checked for updates
// THEN it has some
func TestHasUpdatesIsTrueForANewerPackage(t *testing.T) {
	// Arrange
	fake := newUpdatesFake()
	fake.Reply(todaysPackages, toolruntest.Reply{Output: `{"components":[{"type":"library","name":"musl","version":"1.2.6-r8"},{"type":"library","name":"zlib","version":"1.4-r0"}]}`})

	// Act
	updates, err := Image{Repository: "calendar-notes-api"}.HasUpdates(fake, "v0.3.0", "2026-12-30")

	// Assert
	if !updates || err != nil {
		t.Errorf("HasUpdates() = %t, %v; want true, nil", updates, err)
	}
}

// GIVEN version "v0.3.0" has Node.js 24.1.0 from its base image
// AND the build with today's date has Node.js 24.1.1
// WHEN the image is checked for updates
// THEN it has some
func TestHasUpdatesIsTrueForANewerBaseImage(t *testing.T) {
	// Arrange
	fake := newUpdatesFake()
	fake.Reply(buildEnv, toolruntest.Reply{Output: `["NODE_VERSION=24.1.1"]`})

	// Act
	updates, err := Image{Repository: "calendar-notes-api"}.HasUpdates(fake, "v0.3.0", "2026-12-30")

	// Assert
	if !updates || err != nil {
		t.Errorf("HasUpdates() = %t, %v; want true, nil", updates, err)
	}
}

// GIVEN the build with today's date has the base image of version "v0.3.0"
// AND it has the same packages, listed in another order
// WHEN the image is checked for updates
// THEN it has none
// AND it was built once, with today's date
// AND no build is left on the machine
func TestHasUpdatesIsFalseForTheSamePackages(t *testing.T) {
	// Arrange
	fake := newUpdatesFake()
	fake.Reply(todaysPackages, toolruntest.Reply{Output: `{"components":[{"type":"library","name":"zlib","version":"1.4-r0"},{"type":"library","name":"musl","version":"1.2.6-r7"}]}`})

	// Act
	updates, err := Image{Repository: "calendar-notes-api"}.HasUpdates(fake, "v0.3.0", "2026-12-30")

	// Assert
	want := []string{
		"docker image rm calendar-notes-api:build",
		"docker build --provenance=false --pull --build-arg UPGRADE_DAY=2026-12-30 -t calendar-notes-api:build .",
		registryManifest,
		releasedEnv,
		buildEnv,
		"git config --type=path --get pipeline.trivy",
		releasedPackages,
		todaysPackages,
		"docker image rm calendar-notes-api:build",
	}
	if updates || err != nil || !slices.Equal(fake.Calls(), want) {
		t.Errorf("HasUpdates() = %t, %v, Calls() = %q; want false, nil, %q", updates, err, fake.Calls(), want)
	}
}
