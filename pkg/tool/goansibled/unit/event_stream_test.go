package unit

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/model/event_line"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/model/task_result"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/unit/store_tester"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/worker/apply_runner/event_writer"
	"testing"
)

func TestPlaybookRunStoresEveryEventLine(t *testing.T) {
	o := service_tester.New(
		t,
		nil,
		service_tester.WithEvents(constant.FixtureRunEvents),
	)
	o.Service()
	r := o.AwaitRun()
	lines := o.StoredLines(r.Identifier)
	assert.Count(t, 24, lines)
	assert.Integer(t, 1, lines[0].Sequence)
	assert.Integer(t, 24, lines[23].Sequence)
	assert.String(t, "", r.Output)
}

func TestPlaybookRunProjectsTaskPerHost(t *testing.T) {
	o := service_tester.New(
		t,
		nil,
		service_tester.WithEvents(constant.FixtureRunEvents),
	)
	o.Service()
	r := o.AwaitRun()
	var actual []string

	for _, v := range o.StoredTasks(r.Identifier) {
		actual = append(
			actual,
			fmt.Sprintf("%s %s %s", v.Task, v.Host, v.Status),
		)
	}

	assert.Count(t, 11, actual)
	assert.String(t, "Bravo command zulu unreachable", actual[1])
	assert.String(t, "Mike ignored alfa ignored", actual[8])
}

func TestPlaybookRunUsesEventCallback(t *testing.T) {
	o := service_tester.New(t, nil)
	o.Service()
	o.AwaitRun()
	callback, okay := o.Captured(constant.FixtureCallback)
	assert.True(t, okay)
	assert.String(t, "goansibled_jsonl", callback)
}

func TestEventWriterJoinsLineSplitAcrossWrites(t *testing.T) {
	o := store_tester.New(t)
	run := o.Run()
	w := event_writer.New(t.Context(), o.Events, memory.New(), run)

	for _, chunk := range []string{
		"{\"_event\": \"v2_playbook_on_play_st",
		"art\", \"play\": {\"name\": \"alfa\"}}\nbra",
		"vo",
	} {
		_, e := w.Write([]byte(chunk))
		assert.NoError(t, e)
	}

	w.Flush()
	assert.Strings(
		t,
		[]string{
			"{\"_event\": \"v2_playbook_on_play_start\", \"play\": {\"name\": \"alfa\"}}",
			"bravo",
		},
		o.Contents(run),
	)
}

func TestEventCleanupDropsLinesOfDeletedRun(t *testing.T) {
	o := store_tester.New(t)
	kept := o.Run()
	gone := o.Run()

	for _, r := range []uint{kept, gone} {
		assert.NoError(
			t,
			o.Events.Append(
				t.Context(),
				event_line.New(r, 1, "alfa"),
				[]*task_result.Result{task_result.Stub()},
			),
		)
	}

	o.DeleteRun(gone)
	assert.NoError(t, o.Events.Cleanup(t.Context()))
	goneTasks, e := o.Events.Tasks(t.Context(), gone)
	assert.NoError(t, e)
	assert.Strings(t, []string{"alfa"}, o.Contents(kept))
	assert.Strings(t, nil, o.Contents(gone))
	assert.Count(t, 0, goneTasks)
}

func TestAppendLeavesArgumentsUntouched(t *testing.T) {
	o := store_tester.New(t)
	run := o.Run()
	l := event_line.New(run, 1, "golf")
	r := task_result.Stub()
	assert.NoError(t, o.Events.Append(t.Context(), l, []*task_result.Result{r}))
	assert.Integer(t, 0, int(l.Identifier))
	assert.Integer(t, 0, int(r.Identifier))
	assert.Integer(t, 0, int(r.RunIdentifier))
	tasks, e := o.Events.Tasks(t.Context(), run)
	assert.NoError(t, e)
	assert.Count(t, 1, tasks)
}
