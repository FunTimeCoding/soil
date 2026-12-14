package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/strings"
	"github.com/funtimecoding/soil/pkg/strings/constant"
	"testing"
)

func TestAlignRuneStart(t *testing.T) {
	assert.Integer(t, 0, strings.AlignRuneStart("aあb", 0))
	assert.Integer(t, 1, strings.AlignRuneStart("aあb", 1))
	assert.Integer(t, 1, strings.AlignRuneStart("aあb", 2))
	assert.Integer(t, 1, strings.AlignRuneStart("aあb", 3))
	assert.Integer(t, 4, strings.AlignRuneStart("aあb", 4))
	assert.Integer(t, 5, strings.AlignRuneStart("aあb", 5))
}

func TestContainsLower(t *testing.T) {
	assert.True(t, strings.ContainsLower("TestFixture", "fixture"))
	assert.False(t, strings.ContainsLower("TestFixture", "other"))
}

func TestCountRune(t *testing.T) {
	assert.Integer(t, 0, strings.CountRune("a", 'b'))
	assert.Integer(t, 1, strings.CountRune("a", 'a'))
	assert.Integer(t, 2, strings.CountRune("aa", 'a'))
}

func TestElementAfterSkip(t *testing.T) {
	assert.String(
		t,
		"b",
		strings.ElementAfterSkip([]string{"a", "b", "a", "c"}, "a", 0),
	)
	assert.String(
		t,
		"c",
		strings.ElementAfterSkip([]string{"a", "b", "a", "c"}, "a", 1),
	)
}

func TestElementAfter(t *testing.T) {
	assert.String(t, "b", strings.ElementAfter([]string{"a", "b"}, "a"))
}

func TestHas(t *testing.T) {
	assert.True(t, strings.Has("abc", "a", "c"))
	assert.False(t, strings.Has("abc", "a", "d"))
	assert.False(t, strings.Has("abc", "x", "c"))
	assert.False(t, strings.Has("abc", "x", "d"))
}

func TestHasWord(t *testing.T) {
	assert.True(t, strings.HasWord("alfa bravo", constant.LowerBravo))
	assert.False(t, strings.HasWord("alfa bravo", "bro"))
	assert.False(t, strings.HasWord("alfa bravo", "bra"))
	assert.False(t, strings.HasWord("alfa bravo", constant.LowerCharlie))
}

func TestIndexOfSkip(t *testing.T) {
	assert.Integer(
		t,
		1,
		strings.OccurrencePosition(
			constant.UpperBravo,
			[]string{
				constant.UpperAlfa,
				constant.UpperBravo,
				constant.UpperCharlie,
				constant.UpperBravo,
			},
			0,
		),
	)
	assert.Integer(
		t,
		3,
		strings.OccurrencePosition(
			constant.UpperBravo,
			[]string{
				constant.UpperAlfa,
				constant.UpperBravo,
				constant.UpperCharlie,
				constant.UpperBravo,
			},
			1,
		),
	)
}

func TestIndexOf(t *testing.T) {
	assert.Integer(
		t,
		1,
		strings.Position(
			constant.UpperBravo,
			[]string{
				constant.UpperAlfa,
				constant.UpperBravo,
				constant.UpperCharlie,
			},
		),
	)
}

func TestIntensity(t *testing.T) {
	v := []string{
		constant.UpperAlfa,
		constant.UpperBravo,
		constant.UpperCharlie,
	}
	assert.String(t, "Alfa", strings.Intensity(v, 0))
	assert.String(t, "Alfa", strings.Intensity(v, 0.33))
	assert.String(t, "Bravo", strings.Intensity(v, 0.34))
	assert.String(t, "Bravo", strings.Intensity(v, 0.66))
	assert.String(t, "Charlie", strings.Intensity(v, 0.67))
	assert.String(t, "Charlie", strings.Intensity(v, 1))
}
