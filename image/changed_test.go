package image

import (
	"slices"
	"testing"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun/toolruntest"
)

// GIVEN version "v0.3.0" of "calendar-notes-db" was tagged on 2026-12-29, UTC
// AND the only commit since then is "ci: time each stage"
// AND the build with that date has the ID "sha256:aaa"
// AND the registry holds "sha256:aaa" as version "0.3.0"
// WHEN the image is checked for a change
// THEN it is unchanged
// AND it was built once, with the date 2026-12-29
func TestChangedIsFalseForTheNewestVersionsImage(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	fake.Reply("git log --format=%s v0.3.0..HEAD", toolruntest.Reply{Output: "ci: time each stage"})
	fake.Reply("git for-each-ref --format=%(creatordate:unix) refs/tags/v0.3.0", toolruntest.Reply{Output: "1798502400"})
	fake.Reply("docker image inspect --format {{.Id}} calendar-notes-db:build", toolruntest.Reply{Output: "sha256:aaa"})
	fake.Reply("curl -s -I -H "+accept+" http://localhost:5001/v2/calendar-notes-db/manifests/0.3.0", toolruntest.Reply{Output: "Docker-Content-Digest: sha256:aaa"})

	// Act
	changed, err := Changed(fake, "v0.3.0", Image{Repository: "calendar-notes-db"})

	// Assert
	want := []string{
		"git log --format=%s v0.3.0..HEAD",
		"git for-each-ref --format=%(creatordate:unix) refs/tags/v0.3.0",
		"docker build --provenance=false --pull --build-arg UPGRADE_DAY=2026-12-29 -t calendar-notes-db:build .",
		"docker image inspect --format {{.Id}} calendar-notes-db:build",
		"curl -s -o /dev/null -w %{http_code} -I -H " + accept + " http://localhost:5001/v2/calendar-notes-db/manifests/0.3.0",
		"curl -s -I -H " + accept + " http://localhost:5001/v2/calendar-notes-db/manifests/0.3.0",
	}
	if changed || err != nil || !slices.Equal(fake.Calls(), want) {
		t.Errorf("Changed() = %t, %v, Calls() = %q; want false, nil, %q", changed, err, fake.Calls(), want)
	}
}

// GIVEN version "v0.3.0" of "calendar-notes-db" was tagged on 2026-12-29, UTC
// AND the build with that date has the ID "sha256:new"
// AND the registry holds "sha256:aaa", with the settings "sha256:bbb", as version "0.3.0"
// WHEN the image is checked for a change
// THEN it is changed
// AND the build with the earlier date is removed
func TestChangedIsTrueForAnotherImage(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	fake.Reply("git for-each-ref --format=%(creatordate:unix) refs/tags/v0.3.0", toolruntest.Reply{Output: "1798502400"})
	fake.Reply("docker image inspect --format {{.Id}} calendar-notes-db:build", toolruntest.Reply{Output: "sha256:new"})
	fake.Reply("curl -s -I -H "+accept+" http://localhost:5001/v2/calendar-notes-db/manifests/0.3.0", toolruntest.Reply{Output: "Docker-Content-Digest: sha256:aaa"})
	fake.Reply("curl -sf -H "+accept+" http://localhost:5001/v2/calendar-notes-db/manifests/0.3.0", toolruntest.Reply{Output: `{"config":{"digest":"sha256:bbb"}}`})

	// Act
	changed, err := Changed(fake, "v0.3.0", Image{Repository: "calendar-notes-db"})

	// Assert
	if !changed || err != nil {
		t.Errorf("Changed() = %t, %v; want true, nil", changed, err)
	}
	if !slices.Contains(fake.Calls(), "docker image rm calendar-notes-db:build") {
		t.Errorf("Calls() = %q; want the build removed", fake.Calls())
	}
}

// Reason: empty commit for fix(security) will ship a new patch release
// GIVEN the only commit since version "v0.3.0" is "fix(security): take the newest system packages"
// WHEN the image is checked for a change
// THEN it is changed
func TestChangedIsTrueForASecurityFix(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	fake.Reply("git log --format=%s v0.3.0..HEAD", toolruntest.Reply{Output: "fix(security): take the newest system packages"})

	// Act
	changed, err := Changed(fake, "v0.3.0", Image{Repository: "calendar-notes-db"})

	// Assert
	if !changed || err != nil {
		t.Errorf("Changed() = %t, %v; want true, nil", changed, err)
	}
}
