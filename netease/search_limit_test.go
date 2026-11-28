package netease

import "testing"

func TestNormalizeSearchLimit(t *testing.T) {
	cases := map[int]int{
		-5:                 DefaultSearchLimit,
		0:                  DefaultSearchLimit,
		1:                  1,
		30:                 30,
		50:                 50,
		MaxSearchLimit:     MaxSearchLimit,
		MaxSearchLimit + 1: MaxSearchLimit,
	}
	for input, want := range cases {
		if got := normalizeSearchLimit(input); got != want {
			t.Fatalf("normalizeSearchLimit(%d) = %d, want %d", input, got, want)
		}
	}
}
