package main

import "testing"

func TestAllCombinations(t *testing.T) {
	count := 0
	for i := 0; i < 16; i++ {
		got := permitted(i&8 != 0, i&4 != 0, i&2 != 0, i&1 != 0)
		want := i == 11 || i == 13 || i == 14 || i == 15
		if got != want {
			t.Fatal("incorrect result", i)
		}
		if got {
			count++
		}
	}
	if count != 4 {
		t.Fatal("expected four allowed cases")
	}
}
func TestFixedEligibility(t *testing.T) {
	for _, tc := range []struct {
		n    int
		want bool
	}{{0, false}, {4, false}, {5, true}, {6, true}} {
		if eligible(credential{"Fiction", tc.n}) != tc.want {
			t.Fatal("boundary failure")
		}
	}
}
