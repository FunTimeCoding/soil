package mock_protocol

import "github.com/funtimecoding/soil/pkg/browser/face"

type Protocol struct {
	evaluation any
	resource   []byte
	failure    error
	behaviour  face.ChromiumPageBehaviour
}
