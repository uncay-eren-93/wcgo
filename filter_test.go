package main

import (
	"reflect"
	"testing"
)

func TestFilterMinBoundary(t *testing.T) {
	counts := Counts{"host": 3, "user": 2, "port": 1}
	got := counts.FilterMin(2)
	want := Counts{"host": 3, "user": 2}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FilterMin(2) = %v, want %v", got, want)
	}
	if len(counts) != 3 {
		t.Fatalf("FilterMin mutated the receiver: %v", counts)
	}
}

func TestTopTieBreak(t *testing.T) {
	counts := Counts{"zebra": 2, "apple": 2, "mango": 1}
	got := counts.Top(2)
	want := []Entry{{Word: "apple", Count: 2}, {Word: "zebra", Count: 2}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Top(2) = %v, want %v", got, want)
	}
}
