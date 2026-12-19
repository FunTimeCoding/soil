package suspended

func New(cause error) *Suspended {
	return &Suspended{cause: cause}
}
