package named_type

import "go/types"

func Embeds(n *types.Named) []string {
	var result []string
	add := func(t types.Type) {
		if e := Named(types.Unalias(t)); e != nil {
			result = append(result, Qualified(e))
		}
	}

	switch u := n.Underlying().(type) {
	case *types.Interface:
		for t := range u.EmbeddedTypes() {
			add(t)
		}
	case *types.Struct:
		for f := range u.Fields() {
			if f.Embedded() {
				add(f.Type())
			}
		}
	}

	return result
}
