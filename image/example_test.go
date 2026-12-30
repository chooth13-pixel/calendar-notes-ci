package image_test

import (
	"fmt"

	"github.com/chooth13-pixel/calendar-notes-ci/image"
	"github.com/chooth13-pixel/calendar-notes-ci/registry"
	"github.com/chooth13-pixel/calendar-notes-ci/toolrun/toolruntest"
)

const accept = "Accept: application/vnd.oci.image.index.v1+json, application/vnd.oci.image.manifest.v1+json, application/vnd.docker.distribution.manifest.list.v2+json, application/vnd.docker.distribution.manifest.v2+json"

func Example() {
	runner := toolruntest.New()
	runner.Reply("docker image inspect --format {{.Id}} calendar-notes-db:build", toolruntest.Reply{Output: "sha256:aaa"})
	runner.Reply("curl -s -o /dev/null -w %{http_code} -I -H "+accept+" http://localhost:5001/v2/calendar-notes-db/blobs/sha256:aaa", toolruntest.Reply{Output: "404"})
	runner.Reply("curl -s -o /dev/null -w %{http_code} -I -H "+accept+" http://localhost:5001/v2/calendar-notes-db/manifests/sha256:aaa", toolruntest.Reply{Output: "404"})
	runner.Reply("curl -s -I -H "+accept+" http://localhost:5001/v2/calendar-notes-db/manifests/0.3.0", toolruntest.Reply{Output: "Docker-Content-Digest: sha256:bbb"})
	db := image.Image{Repository: "calendar-notes-db"}

	previous := db.ID(runner)
	_ = db.Build(runner, "2026-12-30")
	known, _ := db.InRegistry(runner)
	_ = db.Push(runner, "0.3.0")
	fingerprint, _ := registry.Fingerprint(runner, db.Repository, "0.3.0")
	fmt.Println("Fingerprint: " + fingerprint)
	line := image.Line("Db image", fingerprint, known)
	_ = image.Pin(runner, "../gitops", "db", "0.3.0", fingerprint, line)
	db.KeepLatest(runner, "0.3.0", previous)

	fmt.Println(line)
	// Output:
	// calendar-notes-db already in the registry: false
	// Fingerprint: sha256:bbb
	// Db image: sha256:bbb (for cleanup purpose)
}

func ExampleChanged() {
	runner := toolruntest.New()
	runner.Reply("git for-each-ref --format=%(creatordate:unix) refs/tags/v0.3.0", toolruntest.Reply{Output: "1798502400"})
	runner.Reply("docker image inspect --format {{.Id}} calendar-notes-db:build", toolruntest.Reply{Output: "sha256:aaa"})
	runner.Reply("curl -s -I -H "+accept+" http://localhost:5001/v2/calendar-notes-db/manifests/0.3.0", toolruntest.Reply{Output: "Docker-Content-Digest: sha256:aaa"})
	db := image.Image{Repository: "calendar-notes-db"}

	changed, _ := image.Changed(runner, "v0.3.0", db)
	if !changed {
		_ = image.TestPipeline(runner, "../gitops")
	}

	fmt.Println(runner.Calls()[len(runner.Calls())-1])
	// Output:
	// calendar-notes-db is the same as in v0.3.0.
	// go -C ../gitops run ./scripts/cmd/test-pipeline
}
