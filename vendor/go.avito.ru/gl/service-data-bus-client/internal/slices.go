package internal

// CastSlice simplify casting of slices. It does not provide compile-time errors in case
// of non-castable types, so be careful when using, or it can panic!
func CastSlice[T, F any](in []F) []T {
	var def T
	res := make([]T, 0, len(in))
	for _, v := range in {
		if any(v) == nil {
			res = append(res, def)
		} else {
			res = append(res, any(v).(T))
		}
	}
	return res
}
