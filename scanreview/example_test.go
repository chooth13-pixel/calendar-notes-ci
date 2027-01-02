package scanreview_test

import (
	"fmt"
	"os"

	"github.com/chooth13-pixel/calendar-notes-ci/scanreview"
	"github.com/chooth13-pixel/calendar-notes-ci/toolrun"
)

// Reason: this example has no Output lines, so go test only builds it: run, it would write the exception files into this package's folder.
func ExampleExceptions() {
	exceptions := scanreview.Exceptions{Repo: "calendar-notes-gitops"}

	err := exceptions.Check()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		err = exceptions.Write()
	}
	fmt.Println(err)
}

// Reason: this example has no Output lines, so go test only builds it: run, it would call trivy and write the decisions file into this package's folder.
func ExampleReview() {
	err := scanreview.Review{
		Runner: toolrun.Real{},
		Trivy:  "trivy",
		Images: []scanreview.Image{
			{Ref: "docker.io/grafana/grafana:13.4.0", Chart: "grafana 10.1.0"},
			{Ref: "quay.io/example/tool:1.0"},
		},
	}.Run()
	fmt.Println(err)
}
