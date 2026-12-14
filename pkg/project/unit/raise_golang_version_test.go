package unit

import (
	"github.com/coreos/go-semver/semver"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/project"
	"testing"
)

func TestRaiseGolangVersionContainerfile(t *testing.T) {
	assert.String(
		t,
		"FROM golang:1.27.6-trixie\nRUN go version\n",
		project.RaiseGolangVersion(
			"FROM golang:1.27.5-trixie\nRUN go version\n",
			semver.New("1.27.6"),
		),
	)
}

func TestRaiseGolangVersionRegistryImage(t *testing.T) {
	assert.String(
		t,
		"  image: docker.io/library/golang:1.27.6-trixie\n",
		project.RaiseGolangVersion(
			"  image: docker.io/library/golang:1.27.5-trixie\n",
			semver.New("1.27.6"),
		),
	)
}

func TestRaiseGolangVersionQuotedConstant(t *testing.T) {
	assert.String(
		t,
		"\tGolangAlpineImage = \"docker.io/library/golang:1.28.0-alpine\"\n",
		project.RaiseGolangVersion(
			"\tGolangAlpineImage = \"docker.io/library/golang:1.27.5-alpine\"\n",
			semver.New("1.28.0"),
		),
	)
}

func TestRaiseGolangVersionKeepsNewer(t *testing.T) {
	assert.String(
		t,
		"FROM golang:1.27.6-alpine\n",
		project.RaiseGolangVersion(
			"FROM golang:1.27.6-alpine\n",
			semver.New("1.27.5"),
		),
	)
}

func TestRaiseGolangVersionKeepsEqual(t *testing.T) {
	assert.String(
		t,
		"FROM golang:1.27.5-alpine\n",
		project.RaiseGolangVersion(
			"FROM golang:1.27.5-alpine\n",
			semver.New("1.27.5"),
		),
	)
}

func TestRaiseGolangVersionRaisesEachMatch(t *testing.T) {
	assert.String(
		t,
		"a golang:1.27.6-trixie\nb golang:1.28.0-alpine\nc golang:1.27.6-alpine\n",
		project.RaiseGolangVersion(
			"a golang:1.27.4-trixie\nb golang:1.28.0-alpine\nc golang:1.27.5-alpine\n",
			semver.New("1.27.6"),
		),
	)
}

func TestRaiseGolangVersionLeavesOtherImages(t *testing.T) {
	assert.String(
		t,
		"image: docker.io/library/alpine:3.25.0\n",
		project.RaiseGolangVersion(
			"image: docker.io/library/alpine:3.25.0\n",
			semver.New("1.27.6"),
		),
	)
}
