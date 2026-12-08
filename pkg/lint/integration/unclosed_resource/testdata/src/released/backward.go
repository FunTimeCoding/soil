package example

import "slices"

type BackwardStack struct {
	resources []*Resource
}

func (s *BackwardStack) Add(r *Resource) *BackwardStack {
	s.resources = append(s.resources, r)

	return s
}

func (s *BackwardStack) Close() {
	for _, r := range slices.Backward(s.resources) {
		r.Close()
	}
}

func UseBackwardStack() *BackwardStack {
	return (&BackwardStack{}).Add(open())
}

type ValuesStack struct {
	resources []*Resource
}

func (s *ValuesStack) Add(r *Resource) *ValuesStack {
	s.resources = append(s.resources, r)

	return s
}

func (s *ValuesStack) Close() {
	for r := range slices.Values(s.resources) {
		r.Close()
	}
}

func UseValuesStack() *ValuesStack {
	return (&ValuesStack{}).Add(open())
}
