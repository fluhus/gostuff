//go:build !go1.27

package sets

// AddKeys adds the keys of a map to a set.
func AddKeys[K comparable, V any](s Set[K], m map[K]V) Set[K] {
	for k := range m {
		s.Add(k)
	}
	return s
}

// AddValues adds the values of a map to a set.
func AddValues[K comparable, V comparable](s Set[V], m map[K]V) Set[V] {
	for _, v := range m {
		s.Add(v)
	}
	return s
}

// AddSet inserts the elements of t to s and returns s.
func (s Set[T]) AddSet(t Set[T]) Set[T] {
	for v := range t {
		s[v] = struct{}{}
	}
	return s
}

// RemoveSet deletes the elements of t from s and returns s.
func (s Set[T]) RemoveSet(t Set[T]) Set[T] {
	for v := range t {
		delete(s, v)
	}
	return s
}
