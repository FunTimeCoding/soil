package errors

func PanicFlush(c Flusher) {
	Panic(c.Flush())
}
