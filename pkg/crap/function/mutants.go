package function

import "github.com/funtimecoding/soil/pkg/crap/mutation"

func (f *Function) Mutants(all []*mutation.Mutant) []*mutation.Mutant {
	var result []*mutation.Mutant

	for _, m := range all {
		if m.Line >= f.Line && m.Line <= f.EndLine {
			result = append(result, m)
		}
	}

	return result
}
