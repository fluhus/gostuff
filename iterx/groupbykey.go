//go:build go1.27

package iterx

import "iter"

// GroupByKey returns an iterator over groups, where each group is an iterator that
// yields elements as long as keyFunc returns the same value.
func GroupByKey[T any, K comparable](it iter.Seq[T], keyFunc func(T) K) iter.Seq2[iter.Seq[T], K] {
	return NewUnreader(it).GroupByKey(keyFunc)
}

// GroupByKey2 returns an iterator over groups, where each group is an iterator that
// yields elements as long as keyFunc returns the same value.
func GroupByKey2[T, S any, K comparable](it iter.Seq2[T, S], keyFunc func(T, S) K) iter.Seq2[iter.Seq2[T, S], K] {
	return NewUnreader2(it).GroupByKey(keyFunc)
}

// GroupByKey returns an iterator over groups, where each group is an iterator that
// yields elements as long as keyFunc returns the same value.
func (r *Unreader[T]) GroupByKey[K comparable](keyFunc func(T) K) iter.Seq2[iter.Seq[T], K] {
	return func(yield func(iter.Seq[T], K) bool) {
		for {
			group, k, ok := r.nextGroupKey(keyFunc)
			if !ok {
				return
			}
			if !yield(group, k) {
				r.stop()
				return
			}
		}
	}
}

// GroupByKey returns an iterator over groups, where each group is an iterator that
// yields elements as long as keyFunc returns the same value.
func (r *Unreader2[T, S]) GroupByKey[K comparable](keyFunc func(T, S) K) iter.Seq2[iter.Seq2[T, S], K] {
	return func(yield func(iter.Seq2[T, S], K) bool) {
		for {
			group, k, ok := r.nextGroupKey(keyFunc)
			if !ok {
				return
			}
			if !yield(group, k) {
				r.stop()
				return
			}
		}
	}
}

// Returns an iterator that yields elements while f(t) is equal.
func (r *Unreader[T]) nextGroupKey[K comparable](f func(T) K) (iter.Seq[T], K, bool) {
	firstT, ok := r.Read()
	if !ok {
		var k K
		return nil, k, false
	}
	k := f(firstT)
	return func(yield func(T) bool) {
		if !yield(firstT) {
			r.stop()
			return
		}
		for {
			t, ok := r.Read()
			if !ok {
				return
			}
			if f(t) != k {
				r.Unread()
				return
			}
			if !yield(t) {
				r.stop()
				return
			}
		}
	}, k, true
}

// Returns an iterator that yields elements while f(t) is equal.
func (r *Unreader2[T, S]) nextGroupKey[K comparable](f func(T, S) K) (iter.Seq2[T, S], K, bool) {
	firstT, firstS, ok := r.Read()
	if !ok {
		var k K
		return nil, k, false
	}
	k := f(firstT, firstS)
	return func(yield func(T, S) bool) {
		if !yield(firstT, firstS) {
			r.stop()
			return
		}
		for {
			t, s, ok := r.Read()
			if !ok {
				return
			}
			if f(t, s) != k {
				r.Unread()
				return
			}
			if !yield(t, s) {
				r.stop()
				return
			}
		}
	}, k, true
}
