package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/client/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/generated/client"
	"testing"
	"time"
)

func TestMockFailsOneMethodByItsValue(t *testing.T) {
	m := mock_client.New()
	m.SeedAlert("DiskFull", nil, time.Now())
	m.Fail(m.GetAlerts, unexpected.Format("page refused"))
	_, e := m.GetAlerts(t.Context(), &client.GetAlertsParams{After: new(0)})
	assert.StringContains(t, "page refused", e.Error())
	status, f := m.GetStatus(t.Context())
	assert.FatalOnError(t, f)
	assert.Integer(t, 1, status.LatestIdentifier)
}
