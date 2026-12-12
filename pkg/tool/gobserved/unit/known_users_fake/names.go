package known_users_fake

func (f *Fake) Names(subjects ...string) (map[string]string, error) {
	result := map[string]string{}

	for _, s := range subjects {
		if n, found := f.Known[s]; found {
			result[s] = n
		}
	}

	return result, nil
}
