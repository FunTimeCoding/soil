package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/lease"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/host"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/collector_tester"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/web/component"
	"testing"
)

func TestAnyHostFindsClaimedLease(t *testing.T) {
	assert.True(
		t,
		component.AnyHost(
			[]*lease.Lease{
				collector_tester.NewLease(
					constant.FixtureAddress,
					constant.FixtureHostname,
					host.New("", 0, ""),
				),
				collector_tester.NewLease(
					constant.FixtureAddress,
					constant.FixtureHostname,
					host.New(
						constant.FixtureDeviceNode,
						constant.FixtureHostIdentifier,
						constant.FixtureDeviceNode,
					),
				),
			},
		),
	)
}

func TestAnyHostRefusesUnclaimedList(t *testing.T) {
	assert.False(
		t,
		component.AnyHost(
			[]*lease.Lease{
				collector_tester.NewLease(
					constant.FixtureAddress,
					constant.FixtureHostname,
					host.New("", 0, ""),
				),
			},
		),
	)
}
