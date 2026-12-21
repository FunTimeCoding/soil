package terraform_plan

import "github.com/funtimecoding/soil/pkg/notation"

func Decode(document []byte) (*Plan, error) {
	result := New()

	if e := notation.DecodeBytes(document, result); e != nil {
		return nil, e
	}

	return result, nil
}
