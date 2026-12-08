package example

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"testing"
)

func TestClean(t *testing.T) {
	var e error
	var p *Thing
	var f *Failure
	var w Wrapper
	assert.FatalOnError(t, e)
	assert.Error(t, e)
	assert.Nil(t, p)
	assert.Nil(t, f)
	assert.NotNil(t, f)
	assert.FatalOnError(t, w)
	assert.True(t, p.Name == "")
	assert.FatalNotNil(t, p)
	t.Log(p.Name)
	assert.NotNil(t, p)
	t.Log(passAlong(p))
	counts := map[string]int{}
	assert.NotNil(t, counts)
	t.Log(counts["alfa"])
}
