package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/relational/unit/backup_service_tester"
	"github.com/funtimecoding/soil/pkg/relational/unit/backup_web_tester"
	"testing"
)

func TestBackupOverviewKeepsUnreachableInstanceQuiet(t *testing.T) {
	r := memory.New()
	body := backup_web_tester.Overview(
		t,
		backup_service_tester.New("alfa", "bravo").WithFailure(
			"bravo",
			unavailable.Format("bravo unreachable since now"),
		),
		r,
	)
	assert.StringContains(t, "alfa", body)
	assert.StringContains(t, "1.0 kB", body)
	assert.StringContains(t, "not reachable", body)
	assert.Count(t, 0, r.Events())
}

func TestBackupOverviewReportsFailingInstance(t *testing.T) {
	r := memory.New()
	body := backup_web_tester.Overview(
		t,
		backup_service_tester.New("alfa", "bravo").WithFailure(
			"bravo",
			errors.New("password authentication failed"),
		),
		r,
	)
	assert.StringContains(t, "alfa", body)
	assert.StringContains(t, "failing", body)
	assert.Count(t, 1, r.Events())
}
