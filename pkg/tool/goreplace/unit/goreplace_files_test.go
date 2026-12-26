package unit

import (
	"bytes"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/goreplace"
	"github.com/funtimecoding/soil/pkg/tool/goreplace/unit/goreplace_tester"
	"testing"
)

func TestFilesApplyEveryFile(t *testing.T) {
	first := goreplace_tester.Target(t, "alfa\n")
	second := goreplace_tester.Target(t, "bravo x\ncharlie x\n")
	var out bytes.Buffer
	assert.NoError(
		t,
		goreplace.RunFiles(
			join.Empty(
				goreplace_tester.FileLine(first),
				goreplace_tester.Blocks("alfa", "ALFA"),
				goreplace_tester.FileLine(second),
				goreplace_tester.Counted(2, " x", " y"),
			),
			false,
			&out,
		),
	)
	assert.String(t, "ALFA\n", system.MustReadFileUnsafe(first))
	assert.String(t, "bravo y\ncharlie y\n", system.MustReadFileUnsafe(second))
	assert.StringContains(t, join.Empty("=== ", second), out.String())
}

func TestFilesWriteNoneWhenOneFails(t *testing.T) {
	first := goreplace_tester.Target(t, "alfa\n")
	second := goreplace_tester.Target(t, "bravo\n")
	var out bytes.Buffer
	e := goreplace.RunFiles(
		join.Empty(
			goreplace_tester.FileLine(first),
			goreplace_tester.Blocks("alfa", "ALFA"),
			goreplace_tester.FileLine(second),
			goreplace_tester.Blocks("delta", "DELTA"),
		),
		false,
		&out,
	)
	assert.Error(t, e)
	assert.StringContains(t, "nothing written\n", e.Error())
	assert.StringContains(
		t,
		join.Empty(second, ":\nblock 1: search not found"),
		e.Error(),
	)
	assert.String(t, "alfa\n", system.MustReadFileUnsafe(first))
	assert.String(t, "", out.String())
}

func TestFilesRefuseTextBeforeFirstFile(t *testing.T) {
	var out bytes.Buffer
	e := goreplace.RunFiles(
		goreplace_tester.Blocks("alfa", "ALFA"),
		false,
		&out,
	)
	assert.Error(t, e)
	assert.StringContains(
		t,
		"line 1: with no FILE argument, start with <<<<<<< FILE <path>",
		e.Error(),
	)
}

func TestFilesRefuseFileNamedTwice(t *testing.T) {
	path := goreplace_tester.Target(t, "alfa\n")
	var out bytes.Buffer
	e := goreplace.RunFiles(
		join.Empty(
			goreplace_tester.FileLine(path),
			goreplace_tester.Blocks("alfa", "ALFA"),
			goreplace_tester.FileLine(path),
			goreplace_tester.Blocks("alfa", "ALFA"),
		),
		false,
		&out,
	)
	assert.Error(t, e)
	assert.StringContains(t, "is named twice", e.Error())
	assert.String(t, "alfa\n", system.MustReadFileUnsafe(path))
}

func TestFilesRefuseEmptyInput(t *testing.T) {
	var out bytes.Buffer
	e := goreplace.RunFiles("", false, &out)
	assert.Error(t, e)
	assert.StringContains(t, "no <<<<<<< FILE lines", e.Error())
}
