package unit

import (
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/unit/scan_tester"
	"testing"
	"testing/fstest"
)

func TestErrorResponseOnCaptured503IsClean(t *testing.T) {
	v := fstest.MapFS{}
	scan_tester.WriteServedSpec(
		v,
		scan_tester.ErrorSpec("503", "ErrorResponse"),
	)
	scan_tester.New(t).NoConcern(
		constant.ErrorResponseOnUncapturedStatusKey,
		scan_tester.New(t).One(v),
	)
}

func TestErrorResponseOn404IsFlagged(t *testing.T) {
	v := fstest.MapFS{}
	scan_tester.WriteServedSpec(
		v,
		scan_tester.ErrorSpec("404", "ErrorResponse"),
	)
	scan_tester.New(t).Concern(
		constant.ErrorResponseOnUncapturedStatusKey,
		scan_tester.New(t).One(v),
	)
}

func TestErrorOn500IsFlagged(t *testing.T) {
	v := fstest.MapFS{}
	scan_tester.WriteServedSpec(v, scan_tester.ErrorSpec("500", "Error"))
	scan_tester.New(t).Concern(
		constant.ErrorOnCapturedStatusKey,
		scan_tester.New(t).One(v),
	)
}

func TestErrorOnUncaptured503IsClean(t *testing.T) {
	v := fstest.MapFS{}
	scan_tester.WriteServedSpec(v, scan_tester.ErrorSpec("503", "Error"))
	scan_tester.New(t).NoConcern(
		constant.ErrorOnCapturedStatusKey,
		scan_tester.New(t).One(v),
	)
}
