package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan"
	"testing"
	"testing/fstest"
)

func TestCheckIdentityValid(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/constant/constant.go"] = &fstest.MapFile{
		Data: []byte(
			"package constant\n\nimport \"github.com/funtimecoding/soil/pkg/identity\"\n\nvar Identity = identity.New(\"gotestd\", \"test\", \"gotestd\")\n",
		),
	}
	assert.Integer(
		t,
		0,
		len(scan.IdentityConcerns(v, "pkg/tool/gotestd", "gotestd")),
	)
}

func TestCheckIdentityMismatch(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/constant/constant.go"] = &fstest.MapFile{
		Data: []byte(
			"package constant\n\nimport \"github.com/funtimecoding/soil/pkg/identity\"\n\nvar Identity = identity.New(\"wrong\", \"test\", \"wrong\")\n",
		),
	}
	r := scan.IdentityConcerns(v, "pkg/tool/gotestd", "gotestd")
	assert.Integer(t, 1, len(r))
	assert.String(t, "identity_mismatch", r[0].Key)
}

func TestCheckIdentityMissingFile(t *testing.T) {
	r := scan.IdentityConcerns(fstest.MapFS{}, "pkg/tool/gotestd", "gotestd")
	assert.Integer(t, 1, len(r))
	assert.String(t, "identity_missing_file", r[0].Key)
}

func TestCheckIdentityMissingVariable(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/constant/constant.go"] = &fstest.MapFile{
		Data: []byte("package constant\n\nvar Name = \"test\"\n"),
	}
	r := scan.IdentityConcerns(v, "pkg/tool/gotestd", "gotestd")
	assert.Integer(t, 1, len(r))
	assert.String(t, "identity_missing_variable", r[0].Key)
}
