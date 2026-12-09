package failure

func (f *Failure) Set(
	method any,
	e error,
) {
	name := f.ownMethod(method)
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.errors[name] = e
}
