package manager

// ws_read_timeout_test.go — the second-based config value has three distinct
// meanings (default, explicit window, disabled), so the conversion is pinned
// here rather than left to a multiplication that would collapse two of them.

import (
	"testing"
	"time"
)

func TestWSReadTimeoutConversion(t *testing.T) {
	cases := []struct {
		in   int
		want time.Duration
	}{
		{0, 0},                 // unset: transport keeps its 90s default
		{-1, -1},               // explicit opt-out
		{-30, -1},              // any negative means the same thing
		{45, 45 * time.Second}, // explicit window
		{3600, time.Hour},
	}
	for _, c := range cases {
		if got := wsReadTimeout(c.in); got != c.want {
			t.Fatalf("wsReadTimeout(%d)=%s want %s", c.in, got, c.want)
		}
	}
}
