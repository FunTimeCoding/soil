package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/label_holder"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/label_holder_tester"
	"testing"
)

func TestClaimTakesEmptyLabel(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("working")
	c := s.Client()
	claimed, e := c.ClaimLabel(
		t.Context(),
		a.UUID,
		constant.FixtureLabelKey,
		"watch",
		"reconciler",
	)
	assert.FatalOnError(t, e)
	assert.True(t, claimed)
	assert.String(t, "watch", a.Label(constant.FixtureLabelKey))
}

func TestClaimLeavesDeclaredLabelAlone(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("working")
	c := s.Client()
	assert.FatalOnError(
		t,
		c.SetLabel(
			t.Context(),
			a.UUID,
			constant.FixtureLabelKey,
			"bravo",
			"operator",
		),
	)
	claimed, e := c.ClaimLabel(
		t.Context(),
		a.UUID,
		constant.FixtureLabelKey,
		"watch",
		"reconciler",
	)
	assert.FatalOnError(t, e)
	assert.False(t, claimed)
	assert.String(t, "bravo", a.Label(constant.FixtureLabelKey))
}

func TestReleaseLeavesRedeclaredLabelAlone(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("working")
	c := s.Client()
	_, e := c.ClaimLabel(
		t.Context(),
		a.UUID,
		constant.FixtureLabelKey,
		"watch",
		"reconciler",
	)
	assert.FatalOnError(t, e)
	assert.FatalOnError(
		t,
		c.SetLabel(
			t.Context(),
			a.UUID,
			constant.FixtureLabelKey,
			"none",
			"operator",
		),
	)
	released, f := c.ReleaseLabel(
		t.Context(),
		a.UUID,
		constant.FixtureLabelKey,
		"watch",
		"reconciler",
	)
	assert.FatalOnError(t, f)
	assert.False(t, released)
	assert.String(t, "none", a.Label(constant.FixtureLabelKey))
}

func TestReleaseRemovesItsOwnLabel(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("working")
	c := s.Client()
	_, e := c.ClaimLabel(
		t.Context(),
		a.UUID,
		constant.FixtureLabelKey,
		"watch",
		"reconciler",
	)
	assert.FatalOnError(t, e)
	released, f := c.ReleaseLabel(
		t.Context(),
		a.UUID,
		constant.FixtureLabelKey,
		"watch",
		"reconciler",
	)
	assert.FatalOnError(t, f)
	assert.True(t, released)
	assert.String(t, "", a.Label(constant.FixtureLabelKey))
}

func TestApplyMovesLabelFromIdleHolder(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("working")
	b := s.NewSession()
	b.Announce("working")
	c := s.Client()
	assert.FatalOnError(
		t,
		c.SetLabel(
			t.Context(),
			b.UUID,
			constant.FixtureLabelKey,
			"watch",
			"reconciler",
		),
	)
	plan := label_holder_tester.Choose(
		label_holder_tester.Active(a.UUID, ""),
		label_holder_tester.Idle(b.UUID, "watch"),
	)
	holder, e := label_holder.Apply(
		t.Context(),
		c,
		plan,
		label_holder_tester.Rule(),
		"reconciler",
	)
	assert.FatalOnError(t, e)
	assert.String(t, a.UUID, holder)
	assert.String(t, "watch", a.Label(constant.FixtureLabelKey))
	assert.String(t, "", b.Label(constant.FixtureLabelKey))
}

func TestApplyAdoptsBesideCompatibleValue(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("working")
	c := s.Client()
	assert.FatalOnError(
		t,
		c.SetLabel(
			t.Context(),
			a.UUID,
			constant.FixtureLabelKey,
			constant.FixtureCompatible,
			"reconciler",
		),
	)
	holder, e := label_holder.Apply(
		t.Context(),
		c,
		label_holder_tester.ChooseBeside(
			constant.FixtureCompatible,
			label_holder_tester.Active(a.UUID, constant.FixtureCompatible),
		),
		label_holder_tester.Rule(constant.FixtureCompatible),
		"reconciler",
	)
	assert.FatalOnError(t, e)
	assert.String(t, a.UUID, holder)
	assert.String(t, "lead,watch", a.Label(constant.FixtureLabelKey))
}
