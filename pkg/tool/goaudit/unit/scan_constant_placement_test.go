package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan"
	"testing"
	"testing/fstest"
)

func TestConstantPlacementStrayFlagged(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/alfa/parse.go"] = &fstest.MapFile{Data: []byte("package alfa\n")}
	v["pkg/alfa/constant.go"] = &fstest.MapFile{Data: []byte("package alfa\n")}
	result := scan.ConstantPlacement(v)
	assert.Integer(t, 1, len(result))
	assert.String(t, "constant_file", result[0].Key)
	assert.String(t, "pkg/alfa/constant.go", result[0].Path)
}

func TestConstantPlacementHomesPass(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/constant/constant.go"] = &fstest.MapFile{
		Data: []byte("package constant\n"),
	}
	v["pkg/alfa/constant/constant.go"] = &fstest.MapFile{
		Data: []byte("package constant\n"),
	}
	v["pkg/alfa/constant/style.go"] = &fstest.MapFile{
		Data: []byte("package constant\n"),
	}
	v["pkg/tool/gotestd/constant/constant.go"] = &fstest.MapFile{
		Data: []byte("package constant\n"),
	}
	assert.Integer(t, 0, len(scan.ConstantPlacement(v)))
}

func TestConstantPlacementDepthFlagged(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/alfa/deep/constant/constant.go"] = &fstest.MapFile{
		Data: []byte("package constant\n"),
	}
	v["cmd/example/alfa/constant/constant.go"] = &fstest.MapFile{
		Data: []byte("package constant\n"),
	}
	v["pkg/tool/constant/constant.go"] = &fstest.MapFile{
		Data: []byte("package constant\n"),
	}
	result := scan.ConstantPlacement(v)
	assert.Integer(t, 3, len(result))
	assert.String(t, "constant_depth", result[0].Key)
	assert.String(t, "cmd/example/alfa/constant", result[0].Path)
	assert.String(t, "pkg/alfa/deep/constant", result[1].Path)
	assert.String(t, "pkg/tool/constant", result[2].Path)
}

func TestConstantPlacementNestedFlagged(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/constant/emoji/emoji.go"] = &fstest.MapFile{
		Data: []byte("package emoji\n"),
	}
	result := scan.ConstantPlacement(v)
	assert.Integer(t, 1, len(result))
	assert.String(t, "constant_nested", result[0].Key)
	assert.String(t, "pkg/constant/emoji", result[0].Path)
}

func TestConstantPlacementNestedStrayPair(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/constant/directory/constant.go"] = &fstest.MapFile{
		Data: []byte("package directory\n"),
	}
	result := scan.ConstantPlacement(v)
	assert.Integer(t, 2, len(result))
	assert.String(t, "constant_nested", result[0].Key)
	assert.String(t, "pkg/constant/directory", result[0].Path)
	assert.String(t, "constant_file", result[1].Key)
	assert.String(t, "pkg/constant/directory/constant.go", result[1].Path)
}

func TestConstantPlacementTestHomePasses(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/constant/unit/constant_test.go"] = &fstest.MapFile{
		Data: []byte("package unit\n"),
	}
	v["pkg/alfa/constant/integration/anchor_test.go"] = &fstest.MapFile{
		Data: []byte("package integration\n"),
	}
	assert.Integer(t, 0, len(scan.ConstantPlacement(v)))
}

func TestConstantPlacementTestdataExempt(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/alfa/testdata/src/pkg/target/constant.go"] = &fstest.MapFile{
		Data: []byte("package target\n"),
	}
	v["pkg/alfa/testdata/src/pkg/deep/constant/constant.go"] = &fstest.MapFile{
		Data: []byte("package constant\n"),
	}
	assert.Integer(t, 0, len(scan.ConstantPlacement(v)))
}

func TestConstantPlacementSorted(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/zulu/constant.go"] = &fstest.MapFile{Data: []byte("package zulu\n")}
	v["pkg/alfa/constant.go"] = &fstest.MapFile{Data: []byte("package alfa\n")}
	result := scan.ConstantPlacement(v)
	assert.Integer(t, 2, len(result))
	assert.String(t, "pkg/alfa/constant.go", result[0].Path)
	assert.String(t, "pkg/zulu/constant.go", result[1].Path)
}
