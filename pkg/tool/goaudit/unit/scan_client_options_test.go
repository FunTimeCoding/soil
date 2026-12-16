package unit

import (
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/unit/scan_tester"
	"testing"
	"testing/fstest"
)

func TestClientWithoutOptionsFlagged(t *testing.T) {
	v := fstest.MapFS{}
	scan_tester.WriteServedSpec(
		v,
		scan_tester.ComponentSpec("    Thing: {type: object}\n"),
	)
	scan_tester.WriteClient(
		v,
		"package client\n\nfunc New(l *locator.Locator, a face.Authorizer) *Client {\n\treturn nil\n}\n",
	)
	o := scan_tester.New(t)
	o.Concern(constant.ClosedClientOptionsKey, o.One(v))
}

func TestClientTakingOptionsClean(t *testing.T) {
	v := fstest.MapFS{}
	scan_tester.WriteServedSpec(
		v,
		scan_tester.ComponentSpec("    Thing: {type: object}\n"),
	)
	scan_tester.WriteClient(
		v,
		"package client\n\nfunc New(l *locator.Locator, a face.Authorizer, o ...stall_client.Option) *Client {\n\treturn nil\n}\n",
	)
	o := scan_tester.New(t)
	o.NoConcern(constant.ClosedClientOptionsKey, o.One(v))
}

func TestDaemonWithoutClientClean(t *testing.T) {
	v := fstest.MapFS{}
	scan_tester.WriteServedSpec(
		v,
		scan_tester.ComponentSpec("    Thing: {type: object}\n"),
	)
	o := scan_tester.New(t)
	o.NoConcern(constant.ClosedClientOptionsKey, o.One(v))
}
