package registry

import (
	"io"
	"os"
	"slices"
	"testing"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun/toolruntest"
)

func captureOutput(t *testing.T, do func()) string {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = writer
	do()
	os.Stdout = stdout
	_ = writer.Close()
	out, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// GIVEN the registry answers for version "0.3.0" of "calendar-notes-db" with the header "Docker-Content-Digest: sha256:bbb"
// WHEN the fingerprint of "0.3.0" is asked for
// THEN it is "sha256:bbb"
func TestFingerprintReadsTheRegistryHeader(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	fake.Reply("curl -s -I -H Accept: "+manifestKinds+" http://localhost:5001/v2/calendar-notes-db/manifests/0.3.0", toolruntest.Reply{Output: "HTTP/1.1 200 OK\nDocker-Content-Digest: sha256:bbb\nContent-Length: 1"})

	// Act
	fingerprint, err := Fingerprint(fake, "calendar-notes-db", "0.3.0")

	// Assert
	if fingerprint != "sha256:bbb" || err != nil {
		t.Errorf("Fingerprint() = %q, %v; want \"sha256:bbb\", nil", fingerprint, err)
	}
}

// GIVEN the registry lists the versions "0.2.1" and "0.3.0" of "calendar-notes-db"
// WHEN it is asked whether it has version "0.3.0"
// THEN the answer is yes
func TestHasVersionIsTrueForAListedVersion(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	fake.Reply("curl -sf http://localhost:5001/v2/calendar-notes-db/tags/list", toolruntest.Reply{Output: `{"name":"calendar-notes-db","tags":["0.2.1","0.3.0"]}`})

	// Act
	has := HasVersion(fake, "calendar-notes-db", "0.3.0")

	// Assert
	if !has {
		t.Errorf("HasVersion() = false; want true")
	}
}

// GIVEN the registry holds calendar-notes-web 1.0.53 and 1.0.54
// WHEN the versions of calendar-notes-web are read
// THEN it returns 1.0.53 and 1.0.54
func TestVersionsReturnsTheRepositorysVersions(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	fake.Reply("curl -sf http://localhost:5001/v2/calendar-notes-web/tags/list", toolruntest.Reply{Output: `{"name":"calendar-notes-web","tags":["1.0.53","1.0.54"]}`})

	// Act
	versions, err := Versions(fake, "calendar-notes-web")

	// Assert
	if err != nil {
		t.Fatalf("Versions() error = %v; want nil", err)
	}
	if !slices.Equal(versions, []string{"1.0.53", "1.0.54"}) {
		t.Errorf("Versions() = %q; want [1.0.53 1.0.54]", versions)
	}
}

// GIVEN the registry holds version "0.3.0" of "calendar-notes-db" with the fingerprint "sha256:aaa" and the settings "sha256:bbb"
// WHEN it is asked whether "0.3.0" is the image with the local ID "sha256:bbb"
// THEN the answer is yes
func TestVersionIsImageMatchesTheSettings(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	fake.Reply("curl -s -I -H Accept: "+manifestKinds+" http://localhost:5001/v2/calendar-notes-db/manifests/0.3.0", toolruntest.Reply{Output: "Docker-Content-Digest: sha256:aaa"})
	fake.Reply("curl -sf -H Accept: "+manifestKinds+" http://localhost:5001/v2/calendar-notes-db/manifests/0.3.0", toolruntest.Reply{Output: `{"config":{"digest":"sha256:bbb"}}`})

	// Act
	same, err := VersionIsImage(fake, "calendar-notes-db", "0.3.0", "sha256:bbb")

	// Assert
	if !same || err != nil {
		t.Errorf("VersionIsImage() = %t, %v; want true, nil", same, err)
	}
}

// GIVEN the registry holds calendar-notes-web image sha256:aaaa
// WHEN that image is removed
// THEN it passes
// AND it deletes the image by its fingerprint
func TestRemoveDeletesTheImage(t *testing.T) {
	// Arrange
	fake := toolruntest.New()

	// Act
	err := Remove(fake, "calendar-notes-web", "sha256:aaaa")

	// Assert
	if err != nil {
		t.Fatalf("Remove() = %v; want nil", err)
	}
	want := []string{"curl -sf -X DELETE http://localhost:5001/v2/calendar-notes-web/manifests/sha256:aaaa"}
	if !slices.Equal(fake.Calls(), want) {
		t.Errorf("calls = %q; want %q", fake.Calls(), want)
	}
}

// GIVEN the registry holds the name calendar-notes-web:1.0.54
// WHEN that name is removed
// THEN it passes
// AND it deletes the name by its version
func TestRemoveNameDeletesTheName(t *testing.T) {
	// Arrange
	fake := toolruntest.New()

	// Act
	err := RemoveName(fake, "calendar-notes-web", "1.0.54")

	// Assert
	if err != nil {
		t.Fatalf("RemoveName() = %v; want nil", err)
	}
	want := []string{"curl -sf -X DELETE http://localhost:5001/v2/calendar-notes-web/manifests/1.0.54"}
	if !slices.Equal(fake.Calls(), want) {
		t.Errorf("calls = %q; want %q", fake.Calls(), want)
	}
}

// GIVEN images were removed from the registry
// WHEN the disk space is freed
// THEN it passes
// AND it runs the registry's garbage collection with its log held back, then restarts the registry
func TestFreeSpaceCollectsGarbageThenRestarts(t *testing.T) {
	// Arrange
	fake := toolruntest.New()

	// Act
	err := FreeSpace(fake, "docker")

	// Assert
	if err != nil {
		t.Fatalf("FreeSpace() = %v; want nil", err)
	}
	want := []string{
		"docker exec calendar-notes-registry sh -c registry garbage-collect /etc/distribution/config.yml 2>&1",
		"docker restart calendar-notes-registry",
	}
	if !slices.Equal(fake.Calls(), want) {
		t.Errorf("calls =\n%q\nwant\n%q", fake.Calls(), want)
	}
}

// GIVEN images were removed from the registry
// AND the registry's garbage collection writes debug log lines
// WHEN the disk space is freed
// THEN it prints only "Disk space freed." and "Registry restarted."
func TestFreeSpacePrintsOnlyItsResultLines(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	fake.Reply("docker exec calendar-notes-registry sh -c registry garbage-collect /etc/distribution/config.yml 2>&1", toolruntest.Reply{Output: "level=debug msg=\"marking manifest\"\nlevel=debug msg=\"blob eligible for deletion\""})

	// Act
	out := captureOutput(t, func() { _ = FreeSpace(fake, "docker") })

	// Assert
	want := "Disk space freed.\nRegistry restarted.\n"
	if out != want {
		t.Errorf("output = %q; want %q", out, want)
	}
}
