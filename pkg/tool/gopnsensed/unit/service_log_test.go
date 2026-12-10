package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/opnsense/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/unit/service_tester"
	"testing"
)

func TestAbsentLogLimitReadsOneHundred(t *testing.T) {
	c := mock_client.New(t)
	_, e := service_tester.New(t, c).Service().Log(t.Context(), 0)
	assert.FatalOnError(t, e)
	assert.Strings(t, []string{"Log 100"}, c.Calls())
}

func TestGivenLogLimitIsKept(t *testing.T) {
	c := mock_client.New(t)
	_, e := service_tester.New(t, c).Service().Log(t.Context(), 7)
	assert.FatalOnError(t, e)
	assert.Strings(t, []string{"Log 7"}, c.Calls())
}
