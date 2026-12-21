package unit

import (
	"context"
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/gobackrestd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobackrestd/types/summary"
	"github.com/funtimecoding/soil/pkg/tool/gobackrestd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/tool/gobackrestd/worker/backup_observer"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"strings"
	"testing"
	"time"
)

func TestPollDropsStanzaNoLongerListed(t *testing.T) {
	stanzas := []string{"alfa", "bravo"}
	y := prometheus.NewRegistry()
	o := backup_observer.New(
		func(context.Context) ([]*summary.Summary, error) {
			s := summary.New(stanzas[0], 0)
			s.Latest["full"] = service_tester.Stanzas("backed_up.json")[0].Backup[0]
			stanzas = stanzas[1:]

			return []*summary.Summary{s}, nil
		},
		time.Minute,
		logger.New(t.Context()),
		memory.New(),
	)
	y.MustRegister(o)
	defer o.Close()
	o.Poll(t.Context())
	o.Poll(t.Context())
	assert.NoError(
		t,
		testutil.GatherAndCompare(
			y,
			strings.NewReader(
				`
# HELP pgbackrest_stanza_status Stanza status code from pgbackrest info, 0 is ok
# TYPE pgbackrest_stanza_status gauge
pgbackrest_stanza_status{stanza="bravo"} 0
# HELP pgbackrest_backup_completion_timestamp_seconds Unix time the latest backup of a type finished
# TYPE pgbackrest_backup_completion_timestamp_seconds gauge
pgbackrest_backup_completion_timestamp_seconds{stanza="bravo",type="full"} 1.794359139e+09
`,
			),
			constant.StatusMetric,
			constant.CompletionMetric,
		),
	)
}

func TestFailedReadKeepsLastSample(t *testing.T) {
	failing := false
	y := prometheus.NewRegistry()
	o := backup_observer.New(
		func(context.Context) ([]*summary.Summary, error) {
			if failing {
				return nil, errors.New("pgbackrest info: exit status 31")
			}

			return []*summary.Summary{summary.New("charlie", 0)}, nil
		},
		time.Minute,
		logger.New(t.Context()),
		memory.New(),
	)
	y.MustRegister(o)
	defer o.Close()
	o.Poll(t.Context())
	failing = true
	o.Poll(t.Context())
	assert.NoError(
		t,
		testutil.GatherAndCompare(
			y,
			strings.NewReader(
				`
# HELP pgbackrest_stanza_status Stanza status code from pgbackrest info, 0 is ok
# TYPE pgbackrest_stanza_status gauge
pgbackrest_stanza_status{stanza="charlie"} 0
`,
			),
			constant.StatusMetric,
		),
	)
}
