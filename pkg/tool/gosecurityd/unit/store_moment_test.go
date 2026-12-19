package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/store/flag"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/store/system"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/unit/security_tester"
	vulnerabilityConstant "github.com/funtimecoding/soil/pkg/vulnerability/constant"
	"testing"
)

func TestCreatedFlagCarriesBothTimes(t *testing.T) {
	s := security_tester.New(t).Store()
	v := flag.Stub()
	v.Subject = vulnerabilityConstant.FixtureIdentifier
	assert.FatalOnError(t, s.Create(v))
	stored, e := s.Flag(vulnerabilityConstant.FixtureIdentifier)
	assert.FatalOnError(t, e)
	assert.False(t, stored.CreateTime.IsZero())
	assert.False(t, stored.UpdateTime.IsZero())
}

func TestPutSystemAgainKeepsCreateTime(t *testing.T) {
	s := security_tester.New(t).Store()
	first := system.Stub()
	first.Name = "alfa"
	assert.FatalOnError(t, s.PutSystem(first, nil))
	created, e := s.System("alfa")
	assert.FatalOnError(t, e)
	assert.False(t, created.CreateTime.IsZero())
	again := system.Stub()
	again.Name = "alfa"
	assert.FatalOnError(t, s.PutSystem(again, nil))
	updated, f := s.System("alfa")
	assert.FatalOnError(t, f)
	assert.True(t, updated.CreateTime.Equal(created.CreateTime))
	assert.False(t, updated.UpdateTime.Before(created.UpdateTime))
}
