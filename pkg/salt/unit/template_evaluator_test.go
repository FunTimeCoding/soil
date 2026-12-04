package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/salt/unit/evaluator_tester"
	"testing"
)

func TestEvaluatorBranchesFollowAssignments(t *testing.T) {
	s := evaluator_tester.New(t)
	assert.Strings(
		t,
		[]string{
			"file renders",
			"include alpha.bookworm fires",
			"include alpha.bullseye never",
			"include alpha.other never",
			"include bravo.recent fires",
			"include charlie.kvm unknown",
			"state delta_proxy fires",
			"state echo_guest fires",
			"state echo_fast unknown",
			"state foxtrot_{{}} never",
			"state foxtrot_none fires",
			"state golf_{{}} fires",
			"state hotel_leaked unknown",
			"state india_{{}} unknown",
			"state juliet_always fires",
		},
		s.Fired("branches.sls", "web1.host.example"),
	)
	assert.Strings(
		t,
		[]string{
			"file renders",
			"include alpha.bookworm never",
			"include alpha.bullseye fires",
			"include alpha.other never",
			"include bravo.recent never",
			"include charlie.kvm unknown",
			"state delta_proxy never",
			"state echo_guest fires",
			"state echo_fast unknown",
			"state foxtrot_{{}} never",
			"state foxtrot_none fires",
			"state golf_{{}} fires",
			"state hotel_leaked unknown",
			"state india_{{}} unknown",
			"state juliet_always fires",
		},
		s.Fired("branches.sls", "web2.host.example"),
	)
	assert.Strings(
		t,
		[]string{
			"file renders",
			"include alpha.bookworm never",
			"include alpha.bullseye never",
			"include alpha.other fires",
			"include bravo.recent never",
			"include charlie.kvm unknown",
			"state delta_proxy never",
			"state echo_guest fires",
			"state echo_fast unknown",
			"state foxtrot_{{}} never",
			"state foxtrot_none fires",
			"state golf_{{}} fires",
			"state hotel_leaked unknown",
			"state india_{{}} unknown",
			"state juliet_always fires",
		},
		s.Fired("branches.sls", "db12.host"),
	)
}

func TestEvaluatorScopes(t *testing.T) {
	s := evaluator_tester.New(t)
	assert.Strings(
		t,
		[]string{
			"file renders",
			"include alpha.eleven fires",
			"include alpha.ten never",
			"state bravo_fast unknown",
			"state charlie_else fires",
			"state delta_shadowed unknown",
			"state echo_flagged unknown",
			"state foxtrot_seen unknown",
			"state hotel_outer fires",
			"state india_module unknown",
			"state golf_always fires",
		},
		s.Fired("scopes.sls", "web1.host.example"),
	)
	assert.Strings(
		t,
		[]string{
			"file renders",
			"include alpha.eleven never",
			"include alpha.ten never",
			"state bravo_fast unknown",
			"state charlie_else never",
			"state delta_shadowed unknown",
			"state echo_flagged unknown",
			"state foxtrot_seen unknown",
			"state hotel_outer fires",
			"state india_module unknown",
			"state golf_always fires",
		},
		s.Fired("scopes.sls", "db12.host"),
	)
}

func TestEvaluatorFailures(t *testing.T) {
	s := evaluator_tester.New(t)
	assert.Strings(
		t,
		[]string{
			"file renders",
			"state kilo_{{}} unknown",
			"state lima_recent fires",
			"state mike_always fires",
		},
		s.Fired("failures.sls", "web1.host.example"),
	)
	assert.Strings(
		t,
		[]string{
			"file renders",
			"state kilo_{{}} unknown",
			"state lima_recent never",
			"state mike_always fires",
		},
		s.Fired("failures.sls", "web2.host.example"),
	)
	assert.Strings(
		t,
		[]string{
			"file fails",
			"state kilo_{{}} fails",
			"state lima_recent fails",
			"state mike_always fails",
		},
		s.Fired("failures.sls", "db12.host"),
	)
}

func TestEvaluatorUncertainFailure(t *testing.T) {
	s := evaluator_tester.New(t)
	assert.Strings(
		t,
		[]string{
			"file may fail",
			"state november_{{}} unknown",
			"state oscar_always unknown",
		},
		s.Fired("uncertain.sls", "web2.host.example"),
	)
	assert.Strings(
		t,
		[]string{
			"file renders",
			"state november_{{}} unknown",
			"state oscar_always fires",
		},
		s.Fired("uncertain.sls", "web1.host.example"),
	)
	assert.Strings(
		t,
		[]string{
			"file renders",
			"state november_{{}} unknown",
			"state oscar_always fires",
		},
		s.Fired("uncertain.sls", "db12.host"),
	)
}
