package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/metric/metric_tester"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/unit/save_tester"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/generated/client"
	"testing"
)

func TestReconcileLeavesUnchangedMemoriesAlone(t *testing.T) {
	o := service_tester.New(t)
	x := t.Context()
	_, e := o.Service().CreateMemory(x, save_tester.Scoped("retry policy", ""))
	assert.NoError(t, e)
	_, f := o.Service().CreateMemory(x, save_tester.Scoped("timeout", "alfa"))
	assert.NoError(t, f)
	m, g := o.Service().CreateMemory(x, save_tester.Scoped("backoff", ""))
	assert.NoError(t, g)
	assert.NoError(t, o.Service().ForgetMemory(x, m.Identifier, "test"))
	pushed := len(o.Indexer.Pushed)
	deleted := len(o.Indexer.Deleted)
	assert.Count(t, 0, o.Service().Reconcile(x))
	assert.Count(t, pushed, o.Indexer.Pushed)
	assert.Count(t, deleted, o.Indexer.Deleted)
}

func TestReconcilePushesDescriptionWriteMissed(t *testing.T) {
	o := service_tester.New(t)
	x := t.Context()
	s := save_tester.Scoped("retry policy", "")
	m, e := o.Service().CreateMemory(x, s)
	assert.NoError(t, e)
	o.Indexer.Failure = validation.New("refused")
	s.Description = "retry policy with backoff"
	_, _, f := o.Service().UpdateMemory(x, m.Identifier, s)
	assert.NoError(t, f)
	assert.Count(t, 1, o.Indexer.Pushed)
	o.Indexer.Failure = nil
	assert.Count(t, 0, o.Service().Reconcile(x))
	assert.Count(t, 2, o.Indexer.Pushed)
	assert.Strings(
		t,
		[]string{"retry policy with backoff"},
		(*o.Indexer.Pushed[1].Metadata)[constant.Description],
	)
	assert.Float(
		t,
		1,
		metric_tester.New(t).Sample(
			o.Registry,
			constant.ReconciledMetric,
			map[string]string{
				constant.CollectionLabel: constant.DefaultCollection,
				constant.OutcomeLabel:    constant.OutcomePushed,
			},
		),
	)
}

func TestReconcileLeavesUnknownDocument(t *testing.T) {
	o := service_tester.New(t)
	x := t.Context()
	_, e := o.Service().CreateMemory(x, save_tester.Scoped("retry policy", ""))
	assert.NoError(t, e)
	_, f := o.Indexer.PostDocument(
		x,
		client.PostDocumentJSONRequestBody{
			Collection: constant.DefaultCollection,
			Path:       "stranger/1",
			Body:       "not ours to judge",
		},
	)
	assert.NoError(t, f)
	assert.Count(t, 0, o.Service().Reconcile(x))
	assert.Count(t, 0, o.Indexer.Deleted)
}
