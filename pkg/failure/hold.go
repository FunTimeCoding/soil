package failure

func (f *Failure) Hold(method any) {
	name := f.ownMethod(method)
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.held[name] = make(chan struct{})
	f.released[name] = make(chan struct{})
}
