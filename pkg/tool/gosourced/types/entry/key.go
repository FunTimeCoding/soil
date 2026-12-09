package entry

func (e *Entry) Key() string {
	if e.Target != nil {
		return e.Target.Key()
	}

	return e.Source.Key()
}
