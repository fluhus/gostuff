//go:build go1.27

package iterx

import "iter"

// GroupByKey returns an iterator over groups, where each group is an iterator that
// yields elements as long as keyFunc returns the same value.
func GroupByKey[T any, K comparable](it iter.Seq[T], keyFunc func(T) K) iter.Seq[iter.Seq[T]] {
	return NewUnreader(it).GroupByKey(keyFunc)
}

// GroupByKey2 returns an iterator over groups, where each group is an iterator that
// yields elements as long as keyFunc returns the same value.
func GroupByKey2[T, S any, K comparable](it iter.Seq2[T, S], keyFunc func(T, S) K) iter.Seq[iter.Seq2[T, S]] {
	return NewUnreader2(it).GroupByKey(keyFunc)
}

// GroupByKey returns an iterator over groups, where each group is an iterator that
// yields elements as long as keyFunc returns the same value.
func (r *Unreader[T]) GroupByKey[K comparable](keyFunc func(T) K) iter.Seq[iter.Seq[T]] {
	return func(yield func(iter.Seq[T]) bool) {
		for {
			group, ok := r.nextGroupKey(keyFunc)
			if !ok {
				return
			}
			if !yield(group) {
				r.stop()
				return
			}
		}
	}
}

// GroupByKey returns an iterator over groups, where each group is an iterator that
// yields elements as long as keyFunc returns the same value.
func (r *Unreader2[T, S]) GroupByKey[K comparable](keyFunc func(T, S) K) iter.Seq[iter.Seq2[T, S]] {
	return func(yield func(iter.Seq2[T, S]) bool) {
		for {
			group, ok := r.nextGroupKey2(keyFunc)
			if !ok {
				return
			}
			if !yield(group) {
				r.stop()
				return
			}
		}
	}
}

// Returns an iterator that yields elements while f(t) is equal.
func (r *Unreader[T]) nextGroupKey[K comparable](f func(T) K) (iter.Seq[T], bool) {
	firstT, ok := r.Read()
	if !ok {
		return nil, false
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
	}, true
}

// Returns an iterator that yields elements while f(t) is equal.
func (r *Unreader2[T, S]) nextGroupKey2[K comparable](f func(T, S) K) (iter.Seq2[T, S], bool) {
	firstT, firstS, ok := r.Read()
	if !ok {
		return nil, false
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
	}, true
}
