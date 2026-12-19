package usage_result

func (r *Result) FableResetText() string {
	if r.FableResetTime.IsZero() {
		return r.FableReset
	}

	return r.FableResetTime.Local().Format("Mon 15:04")
}
