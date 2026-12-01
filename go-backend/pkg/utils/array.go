package utils

func ArrayFind[T any](slice []T, fn func(T) bool) *T {
	for _, item := range slice {
		if fn(item) {
			return &item
		}
	}
	return nil
}

func ArrayFilter[S ~[]T, T any](slice S, f func(T) bool) S {
	ret := make(S, 0, len(slice)/2)
	for _, v := range slice {
		if f(v) {
			ret = append(ret, v)
		}
	}
	return ret
}

func ArrayMap[S ~[]T, T any, R any](slice S, f func(T) R) []R {
	ret := make([]R, len(slice))
	for i, v := range slice {
		ret[i] = f(v)
	}
	return ret
}

func ArrayReduce[S ~[]T, T any](slice S, fn func(T, T) T, initVal T) T {
	for _, val := range slice {
		initVal = fn(initVal, val)
	}
	return initVal
}

func ArrayFindIndex[T any](slice []T, fn func(T) bool) int {
	for index, item := range slice {
		if fn(item) {
			return index
		}
	}
	return -1
}

func ArrayContains[T comparable](slice []T, item T) bool {
	for _, v := range slice {
		if v == item {
			return true
		}
	}
	return false
}

func ArrayUnique[T comparable](slice []T) []T {
	keys := make(map[T]bool)
	list := []T{}
	for _, entry := range slice {
		if _, value := keys[entry]; !value {
			keys[entry] = true
			list = append(list, entry)
		}
	}
	return list
}
