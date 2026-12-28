package references

func NewUnloaded(
	packagePath string,
	cause string,
) *Unloaded {
	return &Unloaded{Package: packagePath, Cause: cause}
}
