package scanreview

import (
	"errors"
	"fmt"
	"os"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun"
)

const keptReports = "security/failed-scans"

const guide = `The scan review decisions: one entry per high or critical finding, grouped by image. The scan review adds and drops entries and fills in the scan fields; a person fills in the decision fields; "go run ` + exceptionsCmd + `" then writes the exception files from the decided entries.

Scan fields:
image: the image, without its tag. version: its tag.
chart: the Helm chart that brings the image in, with its version, such as prometheus 31.3.1, or each such chart, joined by ", ", when more than one does; a subchart's image names its parent chart. A fix can raise the chart, or override the image tag in its settings. Empty when the repo's files name the image directly, so a fix changes the image tag.
finding: the ID of the finding, such as a CVE.
title: what the finding is: Trivy's title, or the first sentence of its description when Trivy's title is missing or cut off.
description: what the finding is, in full, as Trivy describes it; empty when Trivy gives none.
severity: HIGH or CRITICAL, as Trivy rates it.
packages: each vulnerable package by its full ID at its installed version, such as pkg:apk/alpine/busybox@1.37.0-r32. When these or the files change, a decided entry becomes undecided again.
files: for a program with the vulnerable library built in, the files in the image that hold it, such as usr/local/bin/traefik; empty for system packages. An accepted entry names these files in the allow list, or its packages when empty.
fixed_in: the versions with the fix, as Trivy reports them; empty when none exists yet.

Decision fields:
impact: what the finding could do here, such as a crash.
risk: how likely and how bad that is here, such as reachable only from inside the cluster.
action: undecided, upgrade, fix, replace, mitigate, not-affected or accept. not-affected writes a statement in vex.openvex.json, and accept an entry in .trivyignore.yaml; the others write no exception, so the scan still stops on the finding.
previous_action: the action a decided entry had before the review made it undecided again, as its packages or files changed, filled in by the review; empty once the entry is decided again.
reason: why the action fits. It becomes the impact_statement of the VEX statement, or the statement of the allow list entry.
justification: for not-affected only, an OpenVEX justification, such as vulnerable_code_not_in_execute_path.
until: for accept only, the date the allow list entry ends, after which the scan stops on the finding again.
reviewed: the date the decision was last reviewed.`

// Image is one image the scan review scans: Ref is its name with its tag, such as docker.io/grafana/grafana:13.4.0, and Chart the Helm chart that brings it in, with its version, or empty when none does. An image that several charts bring in is listed once per chart, and its entry names each of them.
type Image struct {
	Ref   string
	Chart string
}

// Review brings a repo's decisions file, security/exceptions.yaml, up to date: it scans each of Images with the trivy tool at Trivy, then adds, reopens and drops entries, keeping each decision a person made. It runs in the repo's top folder. A scan report the repo kept in security/failed-scans after a failed scan is used in place of scanning the image it names again.
type Review struct {
	Runner toolrun.Runner
	Trivy  string
	Images []Image
}

type run struct {
	Review
}

// Run scans the images and writes the decisions file.
func (v Review) Run() error {
	// Reason: with no images, the review would write an empty decisions file, dropping every decision a person made.
	if len(v.Images) == 0 {
		return errors.New("the scan review was given no images to scan")
	}
	if _, err := v.Runner.Output(v.Trivy, "--version"); err != nil {
		return fmt.Errorf("trivy was not found at %q. Install it, or point git config pipeline.trivy at it", v.Trivy)
	}
	err := os.MkdirAll("security", 0o755)
	if err != nil {
		return err
	}
	return run{Review: v}.review()
}

func (r run) review() error {
	today, err := r.currentFindings()
	if err != nil {
		return err
	}
	err = r.updateDecisions(today)
	if err != nil {
		return err
	}
	fmt.Println("Updated " + decisionsPath + ".")
	return nil
}
