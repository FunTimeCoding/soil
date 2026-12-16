package notation

func Drop(
	a any,
	key string,
) any {
	var v any
	MustDecodeBytes(MarshalIndentBytes(a), &v, false)

	return dropValue(v, key)
}
