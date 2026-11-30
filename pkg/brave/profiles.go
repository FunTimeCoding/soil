package brave

import (
	"github.com/funtimecoding/soil/pkg/brave/preference"
	"github.com/funtimecoding/soil/pkg/brave/profile"
	"os"
)

func Profiles(settings string) ([]*profile.Profile, error) {
	entries, e := os.ReadDir(settings)

	if e != nil {
		return nil, e
	}

	var result []*profile.Profile

	for _, f := range entries {
		if !profile.IsProfile(f) {
			continue
		}

		r, g := preference.Parse(settings, f.Name())

		if g != nil {
			return nil, g
		}

		if r.Cookie.Accounts == "" {
			continue
		}

		parsed, h := profile.Parse(settings, f.Name(), r.Cookie.Accounts)

		if h != nil {
			return nil, h
		}

		result = append(result, parsed)
	}

	return result, nil
}
