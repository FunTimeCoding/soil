package unit

import (
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/unit/scan_tester"
	"testing"
	"testing/fstest"
)

func TestUnsharedErrorSchemaFlagged(t *testing.T) {
	v := fstest.MapFS{}
	scan_tester.WriteServedSpec(
		v,
		scan_tester.ComponentSpec(
			"    Error:\n      type: object\n      properties:\n        error: {type: string}\n",
		),
	)
	o := scan_tester.New(t)
	o.Concern(constant.UnsharedErrorSchemaKey, o.One(v))
}

func TestSharedErrorSchemaClean(t *testing.T) {
	v := fstest.MapFS{}
	scan_tester.WriteServedSpec(
		v,
		scan_tester.ComponentSpec(
			"    Error:\n      type: object\n      x-go-type: error_response.Error\n      x-go-type-import:\n        path: github.com/funtimecoding/soil/pkg/web/error_response\n",
		),
	)
	o := scan_tester.New(t)
	o.NoConcern(constant.UnsharedErrorSchemaKey, o.One(v))
}

func TestSpecWithoutErrorSchemaClean(t *testing.T) {
	v := fstest.MapFS{}
	scan_tester.WriteServedSpec(
		v,
		scan_tester.ComponentSpec("    Thing: {type: object}\n"),
	)
	o := scan_tester.New(t)
	o.NoConcern(constant.UnsharedErrorSchemaKey, o.One(v))
}
