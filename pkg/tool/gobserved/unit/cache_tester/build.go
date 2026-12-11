package cache_tester

func (o *Tester) build() (int, error) {
	if o.failure != nil {
		return 0, o.failure
	}

	result := int(o.builds.Add(1))

	if o.release != nil {
		if result == 1 {
			close(o.entered)
		}

		<-o.release
	}

	return result, nil
}
