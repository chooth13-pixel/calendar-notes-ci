package checks_test

import (
	"fmt"

	"github.com/chooth13-pixel/calendar-notes-ci/checks"
	"github.com/chooth13-pixel/calendar-notes-ci/toolrun/toolruntest"
)

func ExampleRun() {
	runner := toolruntest.New()
	runner.Reply("go env GOROOT", toolruntest.Reply{Output: "/go-root"})
	runner.Reply("git config --type=path --get pipeline.gitleaks", toolruntest.Reply{ExitCode: 1})
	runner.Reply("git config --type=path --get pipeline.golangciLint", toolruntest.Reply{ExitCode: 1})
	runner.Reply("git config --type=path --get pipeline.govulncheck", toolruntest.Reply{ExitCode: 1})

	err := checks.Run(runner)

	fmt.Println(err)
	for _, call := range runner.Calls() {
		fmt.Println(call)
	}
	// Output:
	// <nil>
	// git log --format=%h %s main..HEAD
	// git config --type=path --get pipeline.gitleaks
	// gitleaks git --no-banner --redact --verbose --log-opts=HEAD .
	// go env GOROOT
	// /go-root/bin/gofmt -l .
	// go vet ./...
	// git config --type=path --get pipeline.golangciLint
	// golangci-lint run ./...
	// go test ./...
	// git config --type=path --get pipeline.govulncheck
	// govulncheck ./...
}
