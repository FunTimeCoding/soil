package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/source/constant"
	"github.com/funtimecoding/soil/pkg/source/imports"
	"github.com/funtimecoding/soil/pkg/source/unit/import_tester"
	"testing"
)

func TestKeeperIsStandardLibrary(t *testing.T) {
	keeper, reason := imports.Keeper(
		"example.org/alfa/pkg/time/clock",
		"time",
		[]string{"example.org/alfa/pkg/time", "time"},
		"example.org/alfa/pkg/time",
		import_tester.Membership("time"),
	)
	assert.String(t, "time", keeper)
	assert.String(t, "stdlib", reason)
}

func TestKeeperIsImportSharingLongestPath(t *testing.T) {
	keeper, reason := imports.Keeper(
		"example.org/alfa/pkg/tool/goalfa/server",
		constant.ConstantPackage,
		[]string{
			"example.org/alfa/pkg/web/constant",
			"example.org/alfa/pkg/tool/goalfa/constant",
		},
		"example.org/alfa/pkg/web/constant",
		import_tester.Membership(),
	)
	assert.String(t, "example.org/alfa/pkg/tool/goalfa/constant", keeper)
	assert.String(t, "own", reason)
}

func TestKeeperOnTieIsDeeperPackage(t *testing.T) {
	keeper, reason := imports.Keeper(
		"example.org/alfa/pkg/tool/goalfa",
		constant.ConstantPackage,
		[]string{
			"example.org/alfa/pkg/constant",
			"example.org/alfa/pkg/monitor/constant",
		},
		"example.org/alfa/pkg/constant",
		import_tester.Membership(),
	)
	assert.String(t, "example.org/alfa/pkg/monitor/constant", keeper)
	assert.String(t, "deeper", reason)
}

func TestKeeperOnEqualDepthIsOneAlreadyPlain(t *testing.T) {
	keeper, reason := imports.Keeper(
		"example.org/alfa/pkg/tool/goalfa",
		constant.ConstantPackage,
		[]string{
			"example.org/alfa/pkg/web/constant",
			"example.org/alfa/pkg/generative/constant",
		},
		"example.org/alfa/pkg/web/constant",
		import_tester.Membership(),
	)
	assert.String(t, "example.org/alfa/pkg/web/constant", keeper)
	assert.String(t, "already plain", reason)
}

func TestKeeperOtherwiseIsFirstByPath(t *testing.T) {
	keeper, reason := imports.Keeper(
		"example.org/alfa/pkg/tool/goalfa",
		constant.ConstantPackage,
		[]string{
			"example.org/alfa/pkg/web/constant",
			"example.org/alfa/pkg/generative/constant",
		},
		"",
		import_tester.Membership(),
	)
	assert.String(t, "example.org/alfa/pkg/generative/constant", keeper)
	assert.String(t, "first by path", reason)
}

func TestKeeperOfVersionNamesIsNobody(t *testing.T) {
	keeper, reason := imports.Keeper(
		"example.org/alfa/pkg/cluster",
		"v1",
		[]string{"example.org/core/v1", "example.org/meta/v1"},
		"example.org/meta/v1",
		import_tester.Membership(),
	)
	assert.String(t, "", keeper)
	assert.String(t, "version name", reason)
}
