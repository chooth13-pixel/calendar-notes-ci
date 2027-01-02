// Package scanreview keeps a repo's image scan decisions, in security/exceptions.yaml, up to date with a new scan of its images, and writes the exception files the image scan reads from them.
package scanreview

import (
	"bytes"
	"errors"
	"fmt"
	"os"

	"go.yaml.in/yaml/v3"
)

const decisionsPath = "security/exceptions.yaml"

type decisionsFile struct {
	Images []imageEntry `yaml:"images"`
}

type imageEntry struct {
	Image    string  `yaml:"image"`
	Version  string  `yaml:"version"`
	Chart    string  `yaml:"chart"`
	Findings []entry `yaml:"findings"`
}

type entry struct {
	Finding     string   `yaml:"finding"`
	Title       string   `yaml:"title"`
	Description string   `yaml:"description"`
	Severity    string   `yaml:"severity"`
	Packages    []string `yaml:"packages"`
	Files       []string `yaml:"files"`
	FixedIn     []string `yaml:"fixed_in"`
	decision    `yaml:",inline"`
}

type decision struct {
	Impact         string `yaml:"impact"`
	Risk           string `yaml:"risk"`
	Action         string `yaml:"action"`
	PreviousAction string `yaml:"previous_action"`
	Reason         string `yaml:"reason"`
	Justification  string `yaml:"justification"`
	Until          string `yaml:"until"`
	Reviewed       string `yaml:"reviewed"`
}

const (
	accept      = "accept"
	notAffected = "not-affected"
)

func readDecisions() (decisionsFile, error) {
	var file decisionsFile
	data, err := os.ReadFile(decisionsPath)
	if errors.Is(err, os.ErrNotExist) {
		return file, nil
	}
	if err != nil {
		return file, err
	}
	err = yaml.Unmarshal(data, &file)
	if err != nil {
		return file, fmt.Errorf("reading %s: %w", decisionsPath, err)
	}
	return file, nil
}

func writeYAML(v any, headComment string) ([]byte, error) {
	var doc yaml.Node
	err := doc.Encode(v)
	if err != nil {
		return nil, err
	}
	doc.HeadComment = headComment
	var out bytes.Buffer
	encoder := yaml.NewEncoder(&out)
	encoder.SetIndent(2)
	err = encoder.Encode(&doc)
	if err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
