package unit

import (
	"bytes"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/goreplace"
	"github.com/funtimecoding/soil/pkg/tool/goreplace/unit/goreplace_tester"
	"testing"
)

func TestCountedBlockReplacesEveryOccurrence(t *testing.T) {
	path := goreplace_tester.Target(t, "alfa x\nbravo x\ncharlie x\n")
	var out bytes.Buffer
	assert.NoError(
		t,
		goreplace.Run(
			path,
			goreplace_tester.Counted(3, " x", " y"),
			false,
			&out,
		),
	)
	assert.String(
		t,
		"alfa y\nbravo y\ncharlie y\n",
		system.MustReadFileUnsafe(path),
	)
	assert.StringContains(t, "1 blocks applied, 3 replacements", out.String())
}

func TestCountedBlockRefusesOtherCount(t *testing.T) {
	path := goreplace_tester.Target(t, "alfa x\nbravo x\ncharlie x\n")
	var out bytes.Buffer
	e := goreplace.Run(
		path,
		goreplace_tester.Counted(2, " x", " y"),
		false,
		&out,
	)
	assert.Error(t, e)
	assert.StringContains(
		t,
		"block 1: search expected 2 times, matches 3, at lines 1, 2, 3",
		e.Error(),
	)
	assert.String(
		t,
		"alfa x\nbravo x\ncharlie x\n",
		system.MustReadFileUnsafe(path),
	)
}

func TestCountBelowOneIsRefused(t *testing.T) {
	path := goreplace_tester.Target(t, "alfa x\n")
	var out bytes.Buffer
	e := goreplace.Run(
		path,
		goreplace_tester.Counted(0, " x", " y"),
		false,
		&out,
	)
	assert.Error(t, e)
	assert.StringContains(t, "block 1: a count is at least 1", e.Error())
}

func TestAmbiguousSearchOffersCount(t *testing.T) {
	path := goreplace_tester.Target(t, "alfa x\nbravo x\n")
	var out bytes.Buffer
	e := goreplace.Run(path, goreplace_tester.Blocks(" x", " y"), false, &out)
	assert.Error(t, e)
	assert.StringContains(t, "or open it with <<<<<<< SEARCH 2", e.Error())
}
