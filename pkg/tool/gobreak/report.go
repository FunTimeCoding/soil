package gobreak

import (
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/system/writer"
	"github.com/funtimecoding/soil/pkg/tool/gobreak/break_result"
	"github.com/funtimecoding/soil/pkg/tool/gobreak/constant"
	"io"
)

func Report(
	w io.Writer,
	results []*break_result.Result,
	passed int,
	asNotation bool,
) int {
	missed := 0
	timed := 0

	for _, r := range results {
		if r.Missed() {
			missed++
		}

		if r.Status == constant.StatusTimedOut {
			timed++
		}
	}

	if asNotation {
		writer.Print(w, constant.LinePrint, notation.Encode(results, false))

		return missed
	}

	writer.Print(w, constant.BaselinePassed, passed)

	for _, r := range results {
		writer.Print(w, constant.LinePrint, r.Line())
	}

	writer.Print(w, constant.Summary, len(results), len(results)-missed)

	if timed > 0 {
		writer.Print(w, constant.TimedOutSummary, timed)
	}

	return missed
}
