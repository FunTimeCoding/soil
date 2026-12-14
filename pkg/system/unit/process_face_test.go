package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/system/face"
	"github.com/funtimecoding/soil/pkg/system/mock_process_client"
	"github.com/funtimecoding/soil/pkg/system/process"
	"github.com/funtimecoding/soil/pkg/system/types/process_entry"
	"testing"
	"time"
)

func TestProcessClientsHoldFace(t *testing.T) {
	assert.Count(
		t,
		2,
		[]face.ProcessClient{process.New(), mock_process_client.New()},
	)
}

func TestMockProcessClientListsAdded(t *testing.T) {
	c := mock_process_client.New()
	assert.Count(t, 0, c.Processes())
	c.Add(process_entry.New(7, 1, soil.Go, time.Unix(100, 0)))
	assert.Count(t, 1, c.Processes())
	assert.String(t, "go", c.Processes()[0].Name)
}
