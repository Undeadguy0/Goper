package utils

func Ptr[T any](v T) *T {
	p := new(T)
	*p = v
	return p
}

type PathSet map[string]struct{}

func IntoSet(s []string) PathSet {
	newSet := make(PathSet, len(s))
	for _, elem := range s {
		newSet[elem] = struct{}{}
	}
	return newSet
}
