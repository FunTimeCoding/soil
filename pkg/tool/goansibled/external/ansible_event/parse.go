package ansible_event

import "github.com/funtimecoding/soil/pkg/notation"

func Parse(line []byte) (*Event, error) {
	var result Event

	if e := notation.DecodeBytes(line, &result); e != nil {
		return nil, e
	}

	return &result, nil
}
