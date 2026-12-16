package preposition_name

import "go/ast"

func fieldTags(file *ast.File) map[*ast.Ident]string {
	result := map[*ast.Ident]string{}
	ast.Inspect(
		file,
		func(n ast.Node) bool {
			s, okay := n.(*ast.StructType)

			if !okay {
				return true
			}

			for _, f := range s.Fields.List {
				if f.Tag == nil {
					continue
				}

				for _, i := range f.Names {
					result[i] = f.Tag.Value
				}
			}

			return true
		},
	)

	return result
}
