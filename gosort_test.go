package main

import (
	"math/rand"
	"reflect"
	"sort"
	"testing"
)

func TestConcurrentSort(t *testing.T) {
	cases := []struct {
		name string
		in   []int
		want []int
	}{
		{"empty", []int{}, []int{}},
		{"single", []int{42}, []int{42}},
		{"sorted", []int{1, 2, 3, 4, 5}, []int{1, 2, 3, 4, 5}},
		{"reverse", []int{5, 4, 3, 2, 1}, []int{1, 2, 3, 4, 5}},
		{"duplicates", []int{5, 2, 8, 2, -1}, []int{-1, 2, 2, 5, 8}},
		{"negatives", []int{-3, 0, -10, 7}, []int{-10, -3, 0, 7}},
	}
	for _, c := range cases {
		got := concurrentSort(append([]int(nil), c.in...))
		if len(c.want) == 0 && len(got) == 0 {
			continue
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestConcurrentSortLarge(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	in := make([]int, 10000)
	for i := range in {
		in[i] = r.Intn(2000) - 1000
	}
	want := append([]int(nil), in...)
	sort.Ints(want)
	got := concurrentSort(in)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("large input: result does not match sort.Ints")
	}
}
