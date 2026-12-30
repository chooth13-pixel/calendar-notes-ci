package image

import (
	"slices"
	"testing"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun/toolruntest"
)

const accept = "Accept: application/vnd.oci.image.index.v1+json, application/vnd.oci.image.manifest.v1+json, application/vnd.docker.distribution.manifest.list.v2+json, application/vnd.docker.distribution.manifest.v2+json"

// GIVEN an image of "calendar-notes-web-e2e" built from "e2e.Dockerfile"
// WHEN it is built on "2026-12-30"
// THEN docker builds it from that file under the local name "calendar-notes-web-e2e:build"
// AND the build upgrades its base packages for that day
func TestBuildBuildsFromTheDockerfile(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	img := Image{Repository: "calendar-notes-web-e2e", Dockerfile: "e2e.Dockerfile"}

	// Act
	err := img.Build(fake, "2026-12-30")

	// Assert
	want := []string{"docker build --provenance=false --pull --build-arg UPGRADE_DAY=2026-12-30 -f e2e.Dockerfile -t calendar-notes-web-e2e:build ."}
	if err != nil || !slices.Equal(fake.Calls(), want) {
		t.Errorf("Build() = %v, Calls() = %q; want nil, %q", err, fake.Calls(), want)
	}
}

// GIVEN the registry has no version "0.3.0" of "calendar-notes-db"
// WHEN the build is pushed as "0.3.0"
// THEN docker tags the build with the registry name for "0.3.0"
// AND pushes that name
func TestPushTagsAndPushesTheVersion(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	fake.Reply("curl -sf http://localhost:5001/v2/calendar-notes-db/tags/list", toolruntest.Reply{Output: `{"name":"calendar-notes-db","tags":["0.2.1"]}`})

	// Act
	err := Image{Repository: "calendar-notes-db"}.Push(fake, "0.3.0")

	// Assert
	want := []string{
		"curl -sf http://localhost:5001/v2/calendar-notes-db/tags/list",
		"docker tag calendar-notes-db:build localhost:5001/calendar-notes-db:0.3.0",
		"docker push localhost:5001/calendar-notes-db:0.3.0",
	}
	if err != nil || !slices.Equal(fake.Calls(), want) {
		t.Errorf("Push() = %v, Calls() = %q; want nil, %q", err, fake.Calls(), want)
	}
}

// GIVEN the build before this run's has the ID "sha256:old"
// AND this run's build has the ID "sha256:new"
// WHEN only the latest images are kept after pushing "0.3.0"
// THEN the pushed version's local name is removed
// AND the build before this run's is removed
func TestKeepLatestRemovesThePushedNameAndThePreviousBuild(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	fake.Reply("docker image inspect --format {{.Id}} calendar-notes-db:build", toolruntest.Reply{Output: "sha256:new"})

	// Act
	Image{Repository: "calendar-notes-db"}.KeepLatest(fake, "0.3.0", "sha256:old")

	// Assert
	want := []string{
		"docker image rm localhost:5001/calendar-notes-db:0.3.0",
		"docker image inspect --format {{.Id}} calendar-notes-db:build",
		"docker image rm sha256:old",
	}
	if !slices.Equal(fake.Calls(), want) {
		t.Errorf("Calls() = %q; want %q", fake.Calls(), want)
	}
}

// GIVEN a build the registry already held
// WHEN its hand-off line is written with the label "Db image"
// THEN the line says the existing image was reused
func TestLineNamesAReusedImage(t *testing.T) {
	// Act
	line := Line("Db image", "sha256:bbb", true)

	// Assert
	if line != "Db image: "+ReusedImage {
		t.Errorf("Line() = %q; want %q", line, "Db image: "+ReusedImage)
	}
}

// GIVEN the build of "calendar-notes-db" has the local ID "sha256:aaa"
// AND the registry answers 404 for its blob and 200 for its manifest
// WHEN the registry is asked whether it holds the build
// THEN the answer is yes
func TestInRegistryIsTrueForAKnownBuild(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	fake.Reply("docker image inspect --format {{.Id}} calendar-notes-db:build", toolruntest.Reply{Output: "sha256:aaa"})
	fake.Reply("curl -s -o /dev/null -w %{http_code} -I -H "+accept+" http://localhost:5001/v2/calendar-notes-db/blobs/sha256:aaa", toolruntest.Reply{Output: "404"})
	fake.Reply("curl -s -o /dev/null -w %{http_code} -I -H "+accept+" http://localhost:5001/v2/calendar-notes-db/manifests/sha256:aaa", toolruntest.Reply{Output: "200"})

	// Act
	known, err := Image{Repository: "calendar-notes-db"}.InRegistry(fake)

	// Assert
	if !known || err != nil {
		t.Errorf("InRegistry() = %t, %v; want true, nil", known, err)
	}
}
