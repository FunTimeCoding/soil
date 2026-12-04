package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/assert/fixture"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosalt/unit/command_tester"
	"testing"
)

func TestReachAnswersRefuseUnparsedReachedFile(t *testing.T) {
	directory := fixture.Path(systemConstant.SaltPath, "unparsed")

	for _, arguments := range [][]string{
		{"why", "alpha", "--directory", directory},
		{"trace", "*", "--directory", directory},
		{"owned", "alpha", "--directory", directory},
	} {
		output, message, code := command_tester.New(t).Run(arguments...)
		assert.Integer(t, 1, code)
		assert.String(t, "", output)
		assert.String(
			t,
			"analysis incomplete, reached files do not parse: bravo (line 4 column 4: tag with not supported, got \"with\")\n",
			message,
		)
	}
}

func TestReachAnswersRefuseUnparsedPossibleFile(t *testing.T) {
	output, message, code := command_tester.New(t).Run(
		"why",
		"alpha",
		"--directory",
		fixture.Path(systemConstant.SaltPath, "unparsed_possible"),
	)
	assert.Integer(t, 1, code)
	assert.String(t, "", output)
	assert.String(
		t,
		"analysis incomplete, reached files do not parse: platform.debian (line 1 column 4: tag with not supported, got \"with\")\n",
		message,
	)
}

func TestOrphansRefusesUnparsedPillarTop(t *testing.T) {
	output, message, code := command_tester.New(t).Run(
		"orphans",
		"--directory",
		fixture.Path(systemConstant.SaltPath, "state"),
		"--pillar",
		fixture.Path(systemConstant.SaltPath, "unparsed_top"),
	)
	assert.Integer(t, 1, code)
	assert.String(t, "", output)
	assert.String(
		t,
		"analysis incomplete, reached files do not parse: pillar:top (line 3 column 4: tag with not supported, got \"with\")\n",
		message,
	)
}
