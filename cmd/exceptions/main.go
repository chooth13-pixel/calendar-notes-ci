// Use it as: go run github.com/chooth13-pixel/calendar-notes-ci/cmd/exceptions [--check], in a repo's top folder, after editing security/exceptions.yaml.
package main

import (
	"errors"
	"fmt"
	"os"
	"path"
	"strings"

	"github.com/chooth13-pixel/calendar-notes-ci/scanreview"
)

func main() {
	check := len(os.Args) == 2 && os.Args[1] == "--check"
	if len(os.Args) > 1 && !check {
		fmt.Fprintln(os.Stderr, "Use it as: go run github.com/chooth13-pixel/calendar-notes-ci/cmd/exceptions [--check]")
		os.Exit(2)
	}
	err := run(check)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(check bool) error {
	repo, err := repoName()
	if err != nil {
		return err
	}
	exceptions := scanreview.Exceptions{Repo: repo}
	if check {
		err = exceptions.Check()
		if err == nil {
			fmt.Println("The scan exceptions match security/exceptions.yaml.")
		}
		return err
	}
	err = exceptions.Write()
	if err == nil {
		fmt.Println("Wrote .trivyignore.yaml and vex.openvex.json from security/exceptions.yaml.")
	}
	return err
}

func repoName() (string, error) {
	goMod, err := os.ReadFile("go.mod")
	if err != nil {
		return "", fmt.Errorf("run it in the repo's top folder, beside go.mod: %w", err)
	}
	for line := range strings.Lines(string(goMod)) {
		if module, found := strings.CutPrefix(line, "module "); found {
			return path.Base(strings.TrimSpace(module)), nil
		}
	}
	return "", errors.New("go.mod names no module")
}
