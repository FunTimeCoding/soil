package keepass

import "github.com/tobischo/gokeepasslib/v3"

func namedGroups(
	g []gokeepasslib.Group,
	name string,
) []*gokeepasslib.Group {
	var result []*gokeepasslib.Group

	for i := range g {
		if g[i].Name == name {
			result = append(result, &g[i])
		}

		result = append(result, namedGroups(g[i].Groups, name)...)
	}

	return result
}
