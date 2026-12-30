package registry_test

import (
	"fmt"

	"github.com/chooth13-pixel/calendar-notes-ci/registry"
	"github.com/chooth13-pixel/calendar-notes-ci/toolrun/toolruntest"
)

func Example() {
	runner := toolruntest.New()
	runner.Reply("curl -sf http://localhost:5001/v2/calendar-notes-web/tags/list", toolruntest.Reply{Output: `{"name":"calendar-notes-web","tags":["1.0.53","1.0.54"]}`})

	versions, _ := registry.Versions(runner, registry.AppPrefix+"web")
	_ = registry.RemoveName(runner, registry.AppPrefix+"web", versions[0])

	fmt.Println(versions)
	// Output:
	// Removed the name calendar-notes-web:1.0.53. Its image stays.
	// [1.0.53 1.0.54]
}
