package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan"
	"testing"
	"testing/fstest"
)

func TestClientConstantsMissingSiblingsFlagged(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/gotest/constant/constant.go"] = &fstest.MapFile{
		Data: []byte(
			`package constant

const TokenEnvironment = "GOTEST_TOKEN"
const HostEnvironment = "GOTEST_HOST"
`,
		),
	}
	c := scan.ClientConstants(v)
	assert.Integer(t, 2, len(c))
}

func TestClientConstantsSplitAcrossPackagesFlagged(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/gotest/constant/constant.go"] = &fstest.MapFile{
		Data: []byte(
			`package constant

const TokenEnvironment = "GOTEST_TOKEN"
`,
		),
	}
	v["pkg/tool/gotestd/constant/constant.go"] = &fstest.MapFile{
		Data: []byte(
			`package constant

const HostEnvironment = "GOTEST_HOST"
const PortEnvironment = "GOTEST_PORT"
const InsecureEnvironment = "GOTEST_INSECURE"
`,
		),
	}
	c := scan.ClientConstants(v)
	assert.Integer(t, 3, len(c))
}

func TestClientConstantsCompleteClean(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/gotest/constant/constant.go"] = &fstest.MapFile{
		Data: []byte(
			`package constant

const (
	HostEnvironment     = "GOTEST_HOST"
	PortEnvironment     = "GOTEST_PORT"
	InsecureEnvironment = "GOTEST_INSECURE"
	TokenEnvironment    = "GOTEST_TOKEN"
)
`,
		),
	}
	c := scan.ClientConstants(v)
	assert.Integer(t, 0, len(c))
}

func TestClientConstantsNoTokenIgnored(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/gotest/constant/constant.go"] = &fstest.MapFile{
		Data: []byte(
			`package constant

const (
	HostEnvironment     = "GOTEST_HOST"
	PortEnvironment     = "GOTEST_PORT"
	InsecureEnvironment = "GOTEST_INSECURE"
)
`,
		),
	}
	c := scan.ClientConstants(v)
	assert.Integer(t, 0, len(c))
}

func TestClientConstantsUpstreamTokenIgnored(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/gotest/constant/constant.go"] = &fstest.MapFile{
		Data: []byte(
			`package constant

const TokenEnvironment = "RUNDECK_TOKEN"
`,
		),
	}
	c := scan.ClientConstants(v)
	assert.Integer(t, 0, len(c))
}
