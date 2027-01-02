package scanreview

import (
	"fmt"
	"os"
	"slices"
)

const undecided = "undecided"

func (r run) updateDecisions(today decisionsFile) error {
	previous, err := readDecisions()
	if err != nil {
		return err
	}
	merged, changes := mergeDecisions(today, previous)
	for _, line := range append(droppedEntries(today, previous), changes...) {
		fmt.Println(line)
	}
	fmt.Println(entryCounts(merged, len(changes)))
	return writeDecisions(merged)
}

func mergeDecisions(today decisionsFile, previous decisionsFile) (decisionsFile, []string) {
	var changes []string
	for i, image := range today.Images {
		for j, current := range image.Findings {
			old, found := findEntry(previous, image.Image, current.Finding)
			status := "kept"
			switch {
			case !found:
				status = "added"
				current.decision = decision{Action: undecided}
			case old.Action != undecided && changedScan(old, current):
				status = "reopened"
				current.decision = old.decision
				current.Action, current.PreviousAction = undecided, old.Action
			default:
				current.decision = old.decision
				if old.Action != undecided {
					current.PreviousAction = ""
				}
			}
			if status != "kept" {
				changes = append(changes, status+" "+image.Image+" "+current.Finding)
			}
			today.Images[i].Findings[j] = current
		}
	}
	return today, changes
}

func findEntry(file decisionsFile, image string, finding string) (entry, bool) {
	for _, candidate := range file.Images {
		if candidate.Image != image {
			continue
		}
		for _, e := range candidate.Findings {
			if e.Finding == finding {
				return e, true
			}
		}
	}
	return entry{}, false
}

func changedScan(old entry, current entry) bool {
	return !sameSet(old.Packages, current.Packages) || !sameSet(old.Files, current.Files)
}

func sameSet(a []string, b []string) bool {
	return slices.Equal(slices.Sorted(slices.Values(a)), slices.Sorted(slices.Values(b)))
}

func droppedEntries(today decisionsFile, previous decisionsFile) []string {
	var dropped []string
	for _, image := range previous.Images {
		for _, e := range image.Findings {
			if _, found := findEntry(today, image.Image, e.Finding); !found {
				dropped = append(dropped, "dropped "+image.Image+" "+e.Finding)
			}
		}
	}
	return dropped
}

func entryCounts(merged decisionsFile, changed int) string {
	total, open := 0, 0
	for _, image := range merged.Images {
		for _, e := range image.Findings {
			total++
			if e.Action == undecided {
				open++
			}
		}
	}
	return fmt.Sprintf("%d kept, %d undecided", total-changed, open)
}

func writeDecisions(file decisionsFile) error {
	out, err := writeYAML(file, guide)
	if err != nil {
		return err
	}
	return os.WriteFile(decisionsPath, out, 0o644)
}
