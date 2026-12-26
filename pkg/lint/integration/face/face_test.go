package face

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint/face"
	"github.com/funtimecoding/soil/pkg/lint/unit/face_tester"
	"testing"
)

func TestUniverseErrorIsImplemented(t *testing.T) {
	o := face_tester.New(t)
	assert.True(t, face.New(o.Loaded).Implements(o.Method("Error")))
}

func TestDirectlyImportedInterfaceIsImplemented(t *testing.T) {
	o := face_tester.New(t)
	assert.True(t, face.New(o.Loaded).Implements(o.Method("MarshalJSON")))
}

func TestIndexSeesInterfaceBehindItsImporter(t *testing.T) {
	o := face_tester.New(t)
	assert.True(
		t,
		face.New(o.Loaded, face.WithIndex(o.Workspace)).Implements(
			o.Method("MarshalText"),
		),
	)
}

func TestWorkspaceSeesInterfaceBehindItsImporter(t *testing.T) {
	o := face_tester.New(t)
	assert.True(
		t,
		face.New(o.Loaded, face.WithWorkspace(o.Workspace)).Implements(
			o.Method("MarshalText"),
		),
	)
}

func TestNameWithAnotherSignatureImplementsNothing(t *testing.T) {
	o := face_tester.New(t)
	assert.False(
		t,
		face.New(o.Loaded, face.WithIndex(o.Workspace)).Implements(
			o.Method("Write"),
		),
	)
}
