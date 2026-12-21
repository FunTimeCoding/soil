package extension_peer

func (x *Extension) Withhold(method string) {
	x.mutex.Lock()
	defer x.mutex.Unlock()
	x.withheld[method] = true
}
