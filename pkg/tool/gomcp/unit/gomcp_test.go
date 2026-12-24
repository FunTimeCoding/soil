package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gomcp/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomcp/unit/gomcp_tester"
	"testing"
)

func TestCallPrintsToolTextFromNamedServer(t *testing.T) {
	o := gomcp_tester.New(t)
	out, failure, code := o.Run(
		constant.CallCommand,
		constant.FixtureServer,
		constant.FixtureAnsweringTool,
		constant.FixtureArguments,
		"--directory",
		o.Directory,
	)
	assert.String(t, "", failure)
	assert.String(t, "hotel kilo\n", out)
	assert.Integer(t, 0, code)
}

func TestCallExitsNonZeroOnToolError(t *testing.T) {
	o := gomcp_tester.New(t)
	out, _, code := o.Run(
		constant.CallCommand,
		constant.FixtureServer,
		constant.FixtureFailingTool,
		"--directory",
		o.Directory,
	)
	assert.Integer(t, 1, code)
	assert.StringContains(t, "juliett refused", out)
}

func TestCallRefusesArgumentsThatAreNoObject(t *testing.T) {
	_, failure, code := gomcp_tester.New(t).Run(
		constant.CallCommand,
		constant.FixtureServer,
		constant.FixtureAnsweringTool,
		"[1]",
	)
	assert.Integer(t, 1, code)
	assert.StringContains(t, "tool arguments are not a JSON object", failure)
}

func TestListNamesServedTools(t *testing.T) {
	o := gomcp_tester.New(t)
	out, _, code := o.Run(
		constant.ListCommand,
		constant.FixtureServer,
		"--directory",
		o.Directory,
	)
	assert.Integer(t, 0, code)
	assert.StringContains(t, "golf: ", out)
	assert.StringContains(t, "india: ", out)
}

func TestUnknownServerIsNamedWithoutHeaders(t *testing.T) {
	o := gomcp_tester.New(t)
	out, failure, code := o.Run(
		constant.ListCommand,
		"foxtrot",
		"--directory",
		o.Directory,
	)
	assert.Integer(t, 1, code)
	assert.StringContains(t, `no server "foxtrot"`, failure)
	assert.StringNotContains(t, "Bearer", join.Empty(out, failure))
}
