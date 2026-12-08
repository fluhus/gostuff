//go:build go1.27

package sets

// AddKeys adds the keys of a map to a set.
func (s Set[T]) AddKeys[V any](m map[T]V) Set[T] {
	for k := range m {
		s.Add(k)
	}
	return s
}

// AddValues adds the values of a map to a set.
func (s Set[T]) AddValues[K comparable](m map[K]T) Set[T] {
	for _, v := range m {
		s.Add(v)
	}
	return s
}

// RemoveKeys deletes the m's keys from s and returns s.
func (s Set[T]) RemoveKeys[V any](m map[T]V) Set[T] {
	for k := range m {
		delete(s, k)
	}
	return s
}

// RemoveValues deletes the m's values from s and returns s.
func (s Set[T]) RemoveValues[K comparable](m map[K]T) Set[T] {
	for _, v := range m {
		delete(s, v)
	}
	return s
}

// Deprecated stuff.
// TODO(amit): Delete on the next release.

// AddKeys adds the keys of a map to a set.
//
// Deprecated: use [Set.AddKeys].
func AddKeys[K comparable, V any](s Set[K], m map[K]V) Set[K] {
	for k := range m {
		s.Add(k)
	}
	return s
}

// AddValues adds the values of a map to a set.
//
// Deprecated: use [Set.AddValues].
func AddValues[K comparable, V comparable](s Set[V], m map[K]V) Set[V] {
	for _, v := range m {
		s.Add(v)
	}
	return s
}

// AddSet inserts the elements of t to s and returns s.
//
// Deprecated: use [Set.AddKeys].
func (s Set[T]) AddSet(t Set[T]) Set[T] {
	for v := range t {
		s[v] = struct{}{}
	}
	return s
}

// RemoveSet deletes the elements of t from s and returns s.
//
// Deprecated: use [Set.RemoveKeys].
func (s Set[T]) RemoveSet(t Set[T]) Set[T] {
	for v := range t {
		delete(s, v)
	}
	return s
}
