package security_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/installed_package"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/system"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/policy_version"
	vulnerabilityConstant "github.com/funtimecoding/soil/pkg/vulnerability/constant"
	"time"
)

func (o *Tester) RemediationFleet() *Tester {
	o.t.Helper()
	o.SecurityTracker.SeedStatus(
		"CVE-2099-20005",
		"tango-utils",
		"trixie",
		vulnerabilityConstant.DebianOpen,
		"",
	)
	o.SecurityTracker.SeedUrgency(
		"CVE-2099-20005",
		"tango-utils",
		"trixie",
		constant.Unimportant,
	)
	o.SecurityTracker.SeedStatus(
		"CVE-2099-20006",
		constant.KernelSource,
		"trixie",
		vulnerabilityConstant.DebianOpen,
		"",
	)
	o.SecurityTracker.SeedStatus(
		"CVE-2099-20007",
		constant.KernelSource,
		"trixie",
		vulnerabilityConstant.DebianResolved,
		"9.12.9-1",
	)

	for identifier, score := range map[string]float64{
		"CVE-2099-20005": 9.5,
		"CVE-2099-20006": 9.4,
		"CVE-2099-20007": 9.2,
	} {
		o.NationalDatabase.SeedScore(
			identifier,
			score,
			"CRITICAL",
			time.Now().Add(-time.Hour),
		)
	}

	o.ScoredFleet()
	o.putKernel(
		"foxtrot",
		"trixie",
		"9.12.1-amd64",
		*installed_package.New(
			"linux-image-9.12.1-amd64",
			"9.12.1-1",
			"linux-signed-amd64",
			"9.12.1+1",
			"",
		),
		*installed_package.New(
			"linux-image-9.12.2-amd64",
			"9.12.2-1",
			"linux-signed-amd64",
			"9.12.2+1",
			"",
		),
	)
	hotel := system.New("hotel", "trixie", 0)
	hotel.Kernel = "9.12.1-amd64"
	hotel.KernelVersions = []*policy_version.Version{
		policy_version.New("9.12.2-1", 500, []string{"trixie-security"}),
	}
	assert.NoError(
		o.t,
		o.System().Put(
			o.t.Context(),
			hotel,
			[]installed_package.Package{
				*installed_package.New(
					"linux-image-9.12.1-amd64",
					"9.12.1-1",
					"linux-signed-amd64",
					"9.12.1+1",
					"",
				),
				*installed_package.New(
					"linux-image-amd64",
					"9.12.1-1",
					"linux-signed-amd64",
					"9.12.1+1",
					"9.12.2-1",
				),
			},
		),
	)
	assert.NoError(
		o.t,
		o.System().Put(o.t.Context(), system.New("golf", "kilo", 0), nil),
	)
	assert.NoError(
		o.t,
		o.System().Put(
			o.t.Context(),
			system.New("delta", "trixie", 0),
			[]installed_package.Package{
				*installed_package.New(
					"libtango5",
					"8.4.0-1",
					"tango-utils",
					"8.4.0-1",
					"",
				),
				*installed_package.New("romeo", "1.0-1", "romeo", "1.0-1", ""),
			},
		),
	)

	return o
}
