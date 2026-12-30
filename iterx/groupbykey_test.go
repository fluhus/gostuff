package iterx

import (
	"slices"
	"testing"
)

func TestGroupByKey(t *testing.T) {
	input := []int{1, 2, 3, 6, 9, 8, 5, 8, 2, 1, 4}
	want := [][]int{{1}, {2}, {3, 6, 9}, {8, 5, 8, 2}, {1, 4}}
	wantK := []int{1, 2, 0, 2, 1}
	var got [][]int
	for g, k := range GroupByKey(slices.Values(input), func(i int) int { return i % 3 }) {
		if k != wantK[0] {
			t.Fatalf("GroupByKey(%v) k=%v, want %v", input, k, wantK[0])
		}
		wantK = wantK[1:]
		var a []int
		for i := range g {
			a = append(a, i)
		}
		got = append(got, a)
	}
	if !slices.EqualFunc(got, want, slices.Equal) {
		t.Fatalf("GroupByKey(%v)=%v, want %v", input, got, want)
	}
}

func TestGroupByKey2(t *testing.T) {
	input := [][2]int{{1, 3}, {2, 2}, {0, 4}, {3, 3}, {2, 5}, {8, -1}}
	it := func(yield func(int, int) bool) {
		for _, x := range input {
			if !yield(x[0], x[1]) {
				return
			}
		}
	}
	want := [][][2]int{{{1, 3}, {2, 2}, {0, 4}}, {{3, 3}}, {{2, 5}, {8, -1}}}
	wantK := []int{4, 6, 7}
	var got [][][2]int
	for g, k := range GroupByKey2(it, func(i, j int) int { return i + j }) {
		if k != wantK[0] {
			t.Fatalf("GroupByKey(%v) k=%v, want %v", input, k, wantK[0])
		}
		wantK = wantK[1:]
		var a [][2]int
		for i, j := range g {
			a = append(a, [2]int{i, j})
		}
		got = append(got, a)
	}
	if !slices.EqualFunc(got, want, slices.Equal) {
		t.Fatalf("GroupByKey(%v)=%v, want %v", input, got, want)
	}
}
