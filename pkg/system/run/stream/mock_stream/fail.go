package mock_stream

func (s *Stream) Fail(
	method any,
	e error,
) {
	s.failures.Set(method, e)
}
