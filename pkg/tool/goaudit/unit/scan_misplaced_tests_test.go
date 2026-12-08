package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan"
	"testing"
	"testing/fstest"
)

func TestMisplacedTestsFlagged(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/alfa/parse_test.go"] = &fstest.MapFile{
		Data: []byte("package alfa\n"),
	}
	v["pkg/alfa/parse.go"] = &fstest.MapFile{Data: []byte("package alfa\n")}
	result := scan.MisplacedTests(v)
	assert.Integer(t, 1, len(result))
	assert.String(t, "misplaced_test", result[0].Key)
	assert.String(t, "pkg/alfa/parse_test.go", result[0].Path)
}

func TestMisplacedTestsHomesPass(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/alfa/unit/parse_test.go"] = &fstest.MapFile{
		Data: []byte("package unit\n"),
	}
	v["pkg/alfa/integration/client/client_test.go"] = &fstest.MapFile{
		Data: []byte("package client\n"),
	}
	v["pkg/tool/gotestd/unit/option_test.go"] = &fstest.MapFile{
		Data: []byte("package unit\n"),
	}
	v["pkg/tool/gotestd/integration/worker/worker_test.go"] = &fstest.MapFile{
		Data: []byte("package worker\n"),
	}
	v["internal/bravo/unit/bravo_test.go"] = &fstest.MapFile{
		Data: []byte("package unit\n"),
	}
	v["charlie/unit/charlie_test.go"] = &fstest.MapFile{
		Data: []byte("package unit\n"),
	}
	assert.Integer(t, 0, len(scan.MisplacedTests(v)))
}

func TestMisplacedTestsTestdataExempt(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/alfa/deep/testdata/src/example/fixture_test.go"] = &fstest.MapFile{
		Data: []byte("package example\n"),
	}
	assert.Integer(t, 0, len(scan.MisplacedTests(v)))
}

func TestMisplacedTestsNestedHomeFlagged(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/alfa/subsystem/integration/client/client_test.go"] = &fstest.MapFile{
		Data: []byte("package client\n"),
	}
	result := scan.MisplacedTests(v)
	assert.Integer(t, 1, len(result))
	assert.String(
		t,
		"pkg/alfa/subsystem/integration/client/client_test.go",
		result[0].Path,
	)
}

func TestMisplacedTestsSorted(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/zulu/zulu_test.go"] = &fstest.MapFile{Data: []byte("package zulu\n")}
	v["pkg/alfa/alfa_test.go"] = &fstest.MapFile{Data: []byte("package alfa\n")}
	result := scan.MisplacedTests(v)
	assert.Integer(t, 2, len(result))
	assert.String(t, "pkg/alfa/alfa_test.go", result[0].Path)
	assert.String(t, "pkg/zulu/zulu_test.go", result[1].Path)
}
