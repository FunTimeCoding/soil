package project

import "github.com/coreos/go-semver/semver"

func RaiseGolangVersion(
	content string,
	v *semver.Version,
) string {
	return RaiseVersion(content, v, `golang:`)
}
