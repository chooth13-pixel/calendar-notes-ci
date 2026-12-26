package secretscan_test

import (
	"fmt"

	"github.com/chooth13-pixel/calendar-notes-ci/secretscan"
	"github.com/chooth13-pixel/calendar-notes-ci/toolrun/toolruntest"
)

func ExampleScan() {
	runner := toolruntest.New()

	err := secretscan.Scan(runner, "gitleaks")

	fmt.Println(err)
	fmt.Println(runner.Calls())
	// Output:
	// <nil>
	// [gitleaks git --no-banner --redact --verbose --log-opts=HEAD .]
}
