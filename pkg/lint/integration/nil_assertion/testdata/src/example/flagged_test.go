package example

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"testing"
)

func TestFlagged(t *testing.T) {
	var e error
	var p *Thing
	var f *Failure
	assert.True(t, e == nil)
	assert.True(t, e != nil)
	assert.True(t, p == nil)
	assert.True(t, nil != p)
	assert.True(t, f == nil)
	assert.Nil(t, e)
	assert.NotNil(t, e)
	assert.FatalOnError(t, f)
	assert.Error(t, f)
	assert.NotNil(t, p)
	assert.True(t, p.Name == "")
}

func TestFlaggedReadsLater(t *testing.T) {
	r := &Response{}
	assert.NotNil(t, r.Body)

	if r.Body.Length > 0 {
		t.Log(r.Body.Length)
	}

	var list []string
	assert.NotNil(t, list)
	t.Log(list[0])
}
