package known_users_fake

import "context"

func (f *Fake) Names(
	_ context.Context,
	subjects ...string,
) (map[string]string, error) {
	result := map[string]string{}

	for _, s := range subjects {
		if n, found := f.Known[s]; found {
			result[s] = n
		}
	}

	return result, nil
}
