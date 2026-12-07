package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/linux/debian/aptly/mock_client"
	"github.com/funtimecoding/soil/pkg/system/linux/debian/package_tester"
	"github.com/funtimecoding/soil/pkg/tool/goaptly/constant"
	"github.com/funtimecoding/soil/pkg/tool/goaptly/unit/command_tester"
	"testing"
)

func TestUploadSkipHeldHeldVersionSkipped(t *testing.T) {
	c := mock_client.New(t)
	c.SeedVersions(constant.DefaultRepository, "alfa", "1.1.0")
	output, _, code := command_tester.New(t).Run(
		c,
		"upload",
		"--skip-held",
		package_tester.New(t).Package(
			systemConstant.DebianGnuZipExtension,
			"Package: alfa\nVersion: 1.1.0\n",
		),
	)
	assert.Integer(t, 0, code)
	assert.StringContains(t, "alfa 1.1.0 is already held in rolling", output)
	assert.Count(t, 0, c.Uploaded())
}

func TestUploadSkipHeldNewVersionUploaded(t *testing.T) {
	c := mock_client.New(t)
	c.SeedVersions(constant.DefaultRepository, "alfa", "1.1.0")
	_, _, code := command_tester.New(t).Run(
		c,
		"upload",
		"--skip-held",
		package_tester.New(t).Package(
			systemConstant.DebianGnuZipExtension,
			"Package: alfa\nVersion: 1.2.0\n",
		),
	)
	assert.Integer(t, 0, code)
	assert.Strings(t, []string{"fixture"}, c.Uploaded())
}

func TestUploadSkipHeldFailedLookupNotUploaded(t *testing.T) {
	c := mock_client.New(t)
	c.Fail(errors.Format("aptly refused", "test"))
	_, failure, code := command_tester.New(t).Run(
		c,
		"upload",
		"--skip-held",
		package_tester.New(t).Package(
			systemConstant.DebianGnuZipExtension,
			"Package: alfa\nVersion: 1.2.0\n",
		),
	)
	assert.Integer(t, 1, code)
	assert.StringContains(t, "aptly refused", failure)
	assert.Count(t, 0, c.Uploaded())
}

func TestUploadWithoutSkipHeldHeldVersionUploaded(t *testing.T) {
	c := mock_client.New(t)
	c.SeedVersions(constant.DefaultRepository, "alfa", "1.1.0")
	command_tester.New(t).Run(
		c,
		"upload",
		package_tester.New(t).Package(
			systemConstant.DebianGnuZipExtension,
			"Package: alfa\nVersion: 1.1.0\n",
		),
	)
	assert.Strings(t, []string{"fixture"}, c.Uploaded())
}
