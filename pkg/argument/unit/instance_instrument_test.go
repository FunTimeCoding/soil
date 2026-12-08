package unit

import (
	"github.com/funtimecoding/soil/pkg/argument/unit/argument_tester"
	"github.com/funtimecoding/soil/pkg/argument/unit/command_recorder"
	"github.com/funtimecoding/soil/pkg/assert"
	"testing"
)

func TestInstrumentedParseBeginsToolCommand(t *testing.T) {
	a := argument_tester.New(t).Instance()
	r := command_recorder.New()
	a.Instrument(r)
	assert.FatalOnError(t, a.ParseArguments(nil))
	assert.Strings(t, []string{"begin gotest"}, r.Entries)
}

func TestFailedParseBeginsNothing(t *testing.T) {
	a := argument_tester.New(t).Instance()
	r := command_recorder.New()
	a.Instrument(r)
	assert.Error(t, a.ParseArguments([]string{"--unknown"}))
	assert.Count(t, 0, r.Entries)
}
