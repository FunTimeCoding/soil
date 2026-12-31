package exception

import "github.com/funtimecoding/soil/pkg/tool/gotelemetryd/types/stack_frame"

type Exception struct {
	Type   string               `json:"type"`
	Value  string               `json:"value"`
	Frames []*stack_frame.Frame `json:"frames,omitempty"`
}
