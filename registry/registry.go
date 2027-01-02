// Package registry reads and removes images in the local image registry, through its HTTP api and its container.
package registry

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun"
)

// Address is the registry's address, which every pushed image name starts with.
const Address = "localhost:5001"

// AppPrefix starts the repository name of every app image of the project, such as "calendar-notes-web".
const AppPrefix = "calendar-notes-"

const container = "calendar-notes-registry"

// Reason: the registry answers with a version's fingerprint only for a kind it is asked for by name.
const manifestKinds = "application/vnd.oci.image.index.v1+json, application/vnd.oci.image.manifest.v1+json, application/vnd.docker.distribution.manifest.list.v2+json, application/vnd.docker.distribution.manifest.v2+json"

// StatusCode is the registry's HTTP status code for one of a repository's blobs or manifests, such as "200" or "404". kind is "blobs" or "manifests", and id a fingerprint or, for a manifest, a version.
func StatusCode(r toolrun.Runner, repository string, kind string, id string) string {
	code, _ := r.Output("curl", "-s", "-o", "/dev/null", "-w", "%{http_code}", "-I", "-H", "Accept: "+manifestKinds, "http://"+Address+"/v2/"+repository+"/"+kind+"/"+id)
	return code
}

// Versions are the versions the registry holds of a repository, such as "calendar-notes-web", none when it has never held one.
func Versions(r toolrun.Runner, repository string) ([]string, error) {
	out, err := r.Output("curl", "-sf", "http://"+Address+"/v2/"+repository+"/tags/list")
	if err != nil {
		return nil, err
	}
	var list struct {
		Tags []string `json:"tags"`
	}
	err = json.Unmarshal([]byte(out), &list)
	return list.Tags, err
}

// HasVersion says whether the registry has a version of a repository by that name.
func HasVersion(r toolrun.Runner, repository string, version string) bool {
	versions, _ := Versions(r, repository)
	return slices.Contains(versions, version)
}

// Fingerprint is the registry's fingerprint of a repository's version, such as "sha256:4f1c...".
func Fingerprint(r toolrun.Runner, repository string, version string) (string, error) {
	headers, _ := r.Output("curl", "-s", "-I", "-H", "Accept: "+manifestKinds, "http://"+Address+"/v2/"+repository+"/manifests/"+version)
	for line := range strings.Lines(headers) {
		header, value, found := strings.Cut(line, ":")
		value = strings.TrimSpace(value)
		if found && strings.EqualFold(header, "docker-content-digest") && strings.HasPrefix(value, "sha256:") {
			return value, nil
		}
	}
	return "", fmt.Errorf("the registry gave no fingerprint for %s version %s", repository, version)
}

// VersionIsImage says whether a repository's version is the image with the local image ID id. It is false when the registry answers that it doesn't hold the version, such as after the registry was made again.
func VersionIsImage(r toolrun.Runner, repository string, version string, id string) (bool, error) {
	if StatusCode(r, repository, "manifests", version) == "404" {
		return false, nil
	}
	fingerprint, err := Fingerprint(r, repository, version)
	if err != nil {
		return false, err
	}
	if fingerprint == id {
		return true, nil
	}
	// Reason: the local image ID is the manifest's fingerprint only with Docker's containerd image store, and the settings blob's otherwise, so both are compared.
	settings, err := settingsFingerprint(r, repository, version)
	return err == nil && settings == id, err
}

// Env is the environment a repository's version sets for its containers, such as "NODE_VERSION=24.1.0", with what its base image sets.
func Env(r toolrun.Runner, repository string, version string) ([]string, error) {
	settings, err := settingsFingerprint(r, repository, version)
	if err != nil {
		return nil, err
	}
	out, err := r.Output("curl", "-sf", "http://"+Address+"/v2/"+repository+"/blobs/"+settings)
	if err != nil {
		return nil, err
	}
	var image struct {
		Config struct {
			Env []string `json:"Env"`
		} `json:"config"`
	}
	err = json.Unmarshal([]byte(out), &image)
	return image.Config.Env, err
}

func settingsFingerprint(r toolrun.Runner, repository string, version string) (string, error) {
	out, err := r.Output("curl", "-sf", "-H", "Accept: "+manifestKinds, "http://"+Address+"/v2/"+repository+"/manifests/"+version)
	if err != nil {
		return "", err
	}
	var manifest struct {
		Config struct {
			Digest string `json:"digest"`
		} `json:"config"`
	}
	err = json.Unmarshal([]byte(out), &manifest)
	return manifest.Config.Digest, err
}

// Remove removes a repository's image with the fingerprint, with every version that names it.
func Remove(r toolrun.Runner, repository string, fingerprint string) error {
	_, err := r.Output("curl", "-sf", "-X", "DELETE", "http://"+Address+"/v2/"+repository+"/manifests/"+fingerprint)
	if err != nil {
		return fmt.Errorf("could not remove %s image %s", repository, fingerprint)
	}
	fmt.Printf("Removed %s image %s.\n", repository, fingerprint)
	return nil
}

// RemoveName removes only the name repository:version, and leaves its image for the other versions that name it.
func RemoveName(r toolrun.Runner, repository string, version string) error {
	_, err := r.Output("curl", "-sf", "-X", "DELETE", "http://"+Address+"/v2/"+repository+"/manifests/"+version)
	if err != nil {
		return fmt.Errorf("could not remove the name %s:%s", repository, version)
	}
	fmt.Printf("Removed the name %s:%s. Its image stays.\n", repository, version)
	return nil
}

// FreeSpace frees the disk space of removed images, then restarts the registry. docker is the path of the docker tool.
func FreeSpace(r toolrun.Runner, docker string) error {
	// Reason: the garbage collect writes its debug log to its error output, which the runner shows in the terminal, so "2>&1" brings it back with the normal output, to print only when it fails.
	out, err := r.Output(docker, "exec", container, "sh", "-c", "registry garbage-collect /etc/distribution/config.yml 2>&1")
	if err != nil {
		fmt.Println(out)
		return fmt.Errorf("could not free the disk space")
	}
	fmt.Println("Disk space freed.")
	// Reason: without a restart, the running registry still remembers the removed layers, so a later push of the same image would skip uploading them and the image would fail to pull.
	out, err = r.Output(docker, "restart", container)
	if err != nil {
		fmt.Println(out)
		return fmt.Errorf("could not restart the registry")
	}
	fmt.Println("Registry restarted.")
	return nil
}
