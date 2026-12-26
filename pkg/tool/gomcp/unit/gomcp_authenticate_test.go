package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomcp/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomcp/unit/gomcp_tester"
	"testing"
)

func TestAuthenticateAcceptedToken(t *testing.T) {
	o := gomcp_tester.New(t)
	out, failure, code := o.Run(
		constant.AuthenticateCommand,
		constant.FixtureServer,
		"--directory",
		o.Directory,
	)
	assert.String(t, "", failure)
	assert.String(t, "bravo: authenticated\n", out)
	assert.Integer(t, 0, code)
}

func TestAuthenticateRejectedToken(t *testing.T) {
	o := gomcp_tester.New(t)
	out, _, code := o.Run(
		constant.AuthenticateCommand,
		constant.FixtureRejectedServer,
		"--directory",
		o.Directory,
	)
	assert.String(t, "lima: rejected (401 Unauthorized)\n", out)
	assert.Integer(t, 1, code)
}

func TestAuthenticateClosedPortIsUnreachable(t *testing.T) {
	o := gomcp_tester.New(t)
	out, _, code := o.Run(
		constant.AuthenticateCommand,
		constant.FixtureClosedServer,
		"--directory",
		o.Directory,
	)
	assert.String(t, "november: unreachable (connection refused)\n", out)
	assert.Integer(t, 1, code)
}

func TestAuthenticateEveryRemoteServer(t *testing.T) {
	o := gomcp_tester.New(t)
	out, _, code := o.Run(
		constant.AuthenticateCommand,
		"--directory",
		o.Directory,
	)
	assert.String(
		t,
		"bravo: authenticated\nlima: rejected (401 Unauthorized)\nnovember: unreachable (connection refused)\n",
		out,
	)
	assert.Integer(t, 1, code)
}

func TestListNamesRejection(t *testing.T) {
	o := gomcp_tester.New(t)
	_, failure, code := o.Run(
		constant.ListCommand,
		constant.FixtureRejectedServer,
		"--directory",
		o.Directory,
	)
	assert.StringContains(
		t,
		"rejected the credential: 401 Unauthorized",
		failure,
	)
	assert.StringNotContains(t, "mike", failure)
	assert.Integer(t, 1, code)
}
