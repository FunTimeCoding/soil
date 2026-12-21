package profile

func (r *Result) WithNotice(notice string) *Result {
	r.Notice = notice

	return r
}
