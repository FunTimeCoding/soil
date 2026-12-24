package classify

import (
	"errors"
	soilErrors "github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/classify/face"
)

func expected(e error) bool {
	var x face.Expected

	return errors.As(e, &x) && x.Expected() || soilErrors.Interrupted(e)
}
