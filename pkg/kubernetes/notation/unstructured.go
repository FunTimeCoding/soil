package notation

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func Unstructured(b []byte) *unstructured.Unstructured {
	result := &unstructured.Unstructured{}
	errors.Panic(result.UnmarshalJSON(b))

	return result
}
