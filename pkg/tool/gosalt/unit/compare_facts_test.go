package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/assert/fixture"
	"github.com/funtimecoding/soil/pkg/salt/types/render_change"
	"github.com/funtimecoding/soil/pkg/salt/types/render_failure"
	"github.com/funtimecoding/soil/pkg/salt/types/snapshot_origin"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosalt/unit/command_tester"
	"testing"
)

func TestCompareFactsAcceptsRemovalNoMinionRenders(t *testing.T) {
	r := command_tester.New(t).FactsCompare(
		"evaluation",
		"common.sls",
		"{% if grains['oscodename'] == 'jessie' %}\n  - jessie\n  - old.{{ grains['os'] | lower }}\n{% endif %}\n",
		"",
		"jessie.sls",
		"old/debian.sls",
	)
	assert.True(t, r.Clean)
	assert.Any(
		t,
		[]*snapshot_origin.Origin{
			{Master: "first", Taken: "2026-01-05T09:30:00Z"},
		},
		r.Facts,
	)
	assert.Strings(t, []string{"jessie", "old.debian"}, r.DeletedStates)
	assert.Strings(t, []string{"jessie"}, r.LostReached)
	assert.Count(t, 0, r.RenderLost)
	assert.Count(t, 0, r.RenderGained)
}

func TestCompareFactsFlagsLostRender(t *testing.T) {
	r := command_tester.New(t).FactsCompare(
		"evaluation",
		"common.sls",
		"{% if grains['os'] == 'Ubuntu' %}\n  - ubuntu\n{% endif %}\n",
		"",
		"ubuntu.sls",
		"extra.sls",
	)
	assert.False(t, r.Clean)
	assert.Any(
		t,
		[]*render_change.Change{
			render_change.New("ubuntu", []string{"db12.host"}),
		},
		r.RenderLost,
	)
	assert.Count(t, 0, r.RenderGained)
}

func TestCompareFactsKeepsMinionsApartByMaster(t *testing.T) {
	r := command_tester.New(t).SnapshotsCompare(
		[]string{
			fixture.Path(systemConstant.SaltPath, "minion_facts", "first.json"),
			fixture.Path(systemConstant.SaltPath, "minion_facts", "third.json"),
		},
		"evaluation",
		"common.sls",
		"{% if grains['os'] == 'Ubuntu' %}\n  - ubuntu\n{% endif %}\n",
		"",
		"ubuntu.sls",
		"extra.sls",
	)
	assert.False(t, r.Clean)
	assert.Any(
		t,
		[]*snapshot_origin.Origin{
			{Master: "first", Taken: "2026-01-05T09:30:00Z"},
			{Master: "third", Taken: "2026-01-05T10:00:00Z"},
		},
		r.Facts,
	)
	assert.Any(
		t,
		[]*render_change.Change{
			render_change.New("ubuntu", []string{"db12.host"}),
		},
		r.RenderLost,
	)
}

func TestCompareFactsFlagsGainedRender(t *testing.T) {
	r := command_tester.New(t).FactsCompare(
		"evaluation",
		"common.sls",
		"{% if grains['oscodename'] == 'jessie' %}",
		"{% if grains['oscodename'] == 'bookworm' %}",
	)
	assert.False(t, r.Clean)
	assert.Count(t, 0, r.RenderLost)
	assert.Any(
		t,
		[]*render_change.Change{
			render_change.New(
				"jessie",
				[]string{"db1.host.example", "web1.host.example"},
			),
			render_change.New(
				"old.debian",
				[]string{"db1.host.example", "web1.host.example"},
			),
		},
		r.RenderGained,
	)
}

func TestCompareFactsFlagsNewFailure(t *testing.T) {
	r := command_tester.New(t).FactsCompare(
		"evaluation",
		"common.sls",
		"    - name: bravo\n",
		"    - name: bravo-{{ grains['osrelease'] }}\n",
	)
	assert.False(t, r.Clean)
	assert.Any(
		t,
		[]*render_failure.Failure{
			render_failure.New("common", []string{"db12.host"}),
		},
		r.NewFails,
	)
	assert.Any(
		t,
		[]*render_change.Change{
			render_change.New("dynamic.kvm", []string{"db12.host"}),
			render_change.New("loop.one", []string{"db12.host"}),
			render_change.New("loop.two", []string{"db12.host"}),
			render_change.New("ubuntu", []string{"db12.host"}),
		},
		r.RenderLost,
	)
}

func TestCompareFactsFlagsNewFailureAlone(t *testing.T) {
	r := command_tester.New(t).FactsCompare(
		"evaluation",
		"dynamic/kvm.sls",
		"    - name: india\n",
		"    - name: india-{{ grains['osrelease'] }}\n",
	)
	assert.False(t, r.Clean)
	assert.Count(t, 0, r.RenderLost)
	assert.Count(t, 0, r.RenderGained)
	assert.Any(
		t,
		[]*render_failure.Failure{
			render_failure.New("dynamic.kvm", []string{"db12.host"}),
		},
		r.NewFails,
	)
}

func TestCompareWithoutFactsJudgesStaticReach(t *testing.T) {
	r := command_tester.New(t).SnapshotsCompare(
		nil,
		"evaluation",
		"common.sls",
		"  - jessie\n",
		"",
		"jessie.sls",
	)
	assert.False(t, r.Clean)
	assert.Count(t, 0, r.Facts)
	assert.Strings(t, []string{"jessie"}, r.LostReached)
	assert.Count(t, 0, r.LostPossible)
	assert.Count(t, 0, r.NewMissing)
	assert.Count(t, 0, r.NewUnreached)
}
