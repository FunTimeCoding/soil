package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/netbox/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/unit/client_tester"
	"testing"
)

func TestClientAnswersNameHeldTwiceOnUpdateAsAmbiguous(t *testing.T) {
	m := mock_client.New()
	m.SeedDevice("alfa")
	m.Failure = ambiguous.Format("netbox holds more than one device named alfa")
	_, e := client_tester.New(t, m).UpdateDevice(
		t.Context(),
		"alfa",
		client.UpdateDeviceRequest{Status: new(constant.StatusActive)},
	)
	assert.True(t, ambiguous.Is(e))
	assert.False(t, validation.Is(e))
	assert.StringContains(t, "more than one device named alfa", e.Error())
}

func TestClientAnswersNameHeldTwiceOnReadAsAmbiguous(t *testing.T) {
	m := mock_client.New()
	m.SeedDevice("alfa")
	m.Failure = ambiguous.Format("netbox holds more than one device named alfa")
	_, e := client_tester.New(t, m).GetDevice(t.Context(), "alfa")
	assert.True(t, ambiguous.Is(e))
}
