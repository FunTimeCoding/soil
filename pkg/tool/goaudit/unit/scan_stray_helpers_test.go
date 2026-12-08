package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan"
	"testing"
	"testing/fstest"
)

func TestStrayHelpersFlagged(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/alfa/unit/parse_test.go"] = &fstest.MapFile{
		Data: []byte("package unit\n"),
	}
	v["pkg/alfa/unit/fixture.go"] = &fstest.MapFile{
		Data: []byte("package unit\n"),
	}
	result := scan.StrayHelpers(v)
	assert.Integer(t, 1, len(result))
	assert.String(t, "stray_helper", result[0].Key)
	assert.String(t, "pkg/alfa/unit/fixture.go", result[0].Path)
}

func TestStrayHelpersPackagePasses(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/alfa/unit/parse_test.go"] = &fstest.MapFile{
		Data: []byte("package unit\n"),
	}
	v["pkg/alfa/unit/parse_tester/fixture.go"] = &fstest.MapFile{
		Data: []byte("package parse_tester\n"),
	}
	assert.Integer(t, 0, len(scan.StrayHelpers(v)))
}

func TestStrayHelpersWithoutTestsPass(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/alfa/parse.go"] = &fstest.MapFile{Data: []byte("package alfa\n")}
	v["pkg/alfa/parse_test.go"] = &fstest.MapFile{
		Data: []byte("package alfa\n"),
	}
	assert.Integer(t, 0, len(scan.StrayHelpers(v)))
}

func TestStrayHelpersTestdataExempt(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/alfa/unit/testdata/src/example/fixture_test.go"] = &fstest.MapFile{
		Data: []byte("package example\n"),
	}
	v["pkg/alfa/unit/testdata/src/example/fixture.go"] = &fstest.MapFile{
		Data: []byte("package example\n"),
	}
	assert.Integer(t, 0, len(scan.StrayHelpers(v)))
}

func TestStrayHelpersIntegrationSubdirectoryFlagged(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/alfad/integration/store/store_test.go"] = &fstest.MapFile{
		Data: []byte("package store\n"),
	}
	v["pkg/tool/alfad/integration/store/seed.go"] = &fstest.MapFile{
		Data: []byte("package store\n"),
	}
	result := scan.StrayHelpers(v)
	assert.Integer(t, 1, len(result))
	assert.String(t, "pkg/tool/alfad/integration/store/seed.go", result[0].Path)
}

func TestStrayHelpersSorted(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/zulu/unit/zulu_test.go"] = &fstest.MapFile{
		Data: []byte("package unit\n"),
	}
	v["pkg/zulu/unit/zulu.go"] = &fstest.MapFile{Data: []byte("package unit\n")}
	v["pkg/alfa/unit/alfa_test.go"] = &fstest.MapFile{
		Data: []byte("package unit\n"),
	}
	v["pkg/alfa/unit/alfa.go"] = &fstest.MapFile{Data: []byte("package unit\n")}
	result := scan.StrayHelpers(v)
	assert.Integer(t, 2, len(result))
	assert.String(t, "pkg/alfa/unit/alfa.go", result[0].Path)
	assert.String(t, "pkg/zulu/unit/zulu.go", result[1].Path)
}
