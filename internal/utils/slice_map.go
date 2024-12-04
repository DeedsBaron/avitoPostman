package utils

func SliceMap[T, U any](arr []T, f func(i int) U) []U {
	if arr == nil {
		return nil
	}

	newArr := make([]U, 0, len(arr))
	for i := range arr {
		newArr = append(newArr, f(i))
	}

	return newArr
}
