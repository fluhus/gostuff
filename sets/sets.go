// Package sets provides generic sets.
package sets

import (
	"encoding/json"

	"golang.org/x/exp/maps"
)

// Set is a convenience wrapper around map[T]struct{}.
type Set[T comparable] map[T]struct{}

// Add inserts the given elements to s and returns s.
func (s Set[T]) Add(t ...T) Set[T] {
	for _, v := range t {
		s[v] = struct{}{}
	}
	return s
}

// Remove deletes the given elements from s and returns s.
func (s Set[T]) Remove(t ...T) Set[T] {
	for _, v := range t {
		delete(s, v)
	}
	return s
}

// Has returns whether t is a member of s.
func (s Set[T]) Has(t T) bool {
	_, ok := s[t]
	return ok
}

// Intersect returns a new set holding the elements that are common
// to s and t.
func (s Set[T]) Intersect(t Set[T]) Set[T] {
	if len(s) > len(t) { // Iterate over the smaller one.
		s, t = t, s
	}
	result := Set[T]{}
	for v := range s {
		if t.Has(v) {
			result.Add(v)
		}
	}
	return result
}

// MarshalJSON implements the json.Marshaler interface.
func (s Set[T]) MarshalJSON() ([]byte, error) {
	return json.Marshal(maps.Keys(s))
}

// UnmarshalJSON implements the json.Unmarshaler interface.
func (s *Set[T]) UnmarshalJSON(b []byte) error {
	var slice []T
	if err := json.Unmarshal(b, &slice); err != nil {
		return err
	}
	if *s == nil {
		*s = Set[T]{}
	}
	s.Add(slice...)
	return nil
}

// Of returns a new set containing the given elements.
func Of[T comparable](t ...T) Set[T] {
	return make(Set[T], len(t)).Add(t...)
}

// FromKeys returns a new set containing the keys of the given map.
func FromKeys[K comparable, V any](m map[K]V) Set[K] {
	return AddKeys(make(Set[K], len(m)), m)
}

// FromValues returns a new set containing the values of the given map.
func FromValues[K comparable, V comparable](m map[K]V) Set[V] {
	return AddValues(Set[V]{}, m)
}
