package events_test

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/AGranosik/halufka/backend/internal/events"
)

// scriptedIntn returns a random source that answers the calls of one split with choices, in
// order. The k-th call must ask for a number below n-k, which is the call of a Fisher-Yates
// shuffle of n items; any other call fails the test. used reports how many choices were taken.
func scriptedIntn(t *testing.T, n int, choices []int) (intn func(int) (int, error), used func() int) {
	t.Helper()
	k := 0
	intn = func(bound int) (int, error) {
		if k >= len(choices) {
			t.Fatalf("call %d of the random source: no choice left", k)
		}
		if want := n - k; bound != want {
			t.Fatalf("call %d of the random source asks for a number below %d, want below %d", k, bound, want)
		}
		v := choices[k]
		k++
		return v, nil
	}
	return intn, func() int { return k }
}

// forEachOutcome calls fn once for every outcome of the random source of a split of n items:
// every tuple of choices whose k-th value is below n-k. It counts the tuples like an odometer,
// so there are n! calls.
func forEachOutcome(n int, fn func(choices []int)) {
	choices := make([]int, n-1)
	for {
		fn(slices.Clone(choices))
		k := len(choices) - 1
		for k >= 0 {
			choices[k]++
			if choices[k] < n-k {
				break
			}
			choices[k] = 0
			k--
		}
		if k < 0 {
			return
		}
	}
}

func factorial(n int) int {
	out := 1
	for i := 2; i <= n; i++ {
		out *= i
	}
	return out
}

func binomial(n, k int) int {
	return factorial(n) / (factorial(k) * factorial(n-k))
}

// requireSplit fails the test unless a and b are two halves of ids: the same size, no user
// in both, and every user of ids in one of them (REQ-T024).
func requireSplit(t *testing.T, ids, a, b []int64) {
	t.Helper()
	if len(a) != len(ids)/2 || len(b) != len(ids)/2 {
		t.Fatalf("team sizes = %d and %d, want %d each", len(a), len(b), len(ids)/2)
	}
	all := slices.Concat(a, b)
	slices.Sort(all)
	want := slices.Clone(ids)
	slices.Sort(want)
	if !slices.Equal(all, want) {
		t.Fatalf("teams %v and %v, want each of %v in exactly one team", a, b, ids)
	}
}

// TestSplitTeamsMakesEverySplitEquallyLikely covers AC-T011 (REQ-T024 to REQ-T026): with a
// random source that goes through all of its outcomes, every split of 4 people into 2 and 2,
// and of 8 people into 4 and 4, comes out equally often. The members of team A decide the split.
func TestSplitTeamsMakesEverySplitEquallyLikely(t *testing.T) {
	t.Parallel()
	for _, n := range []int{4, 8} {
		t.Run(fmt.Sprintf("%d people", n), func(t *testing.T) {
			t.Parallel()
			ids := make([]int64, n)
			for i := range ids {
				ids[i] = int64(100 + i)
			}
			counts := map[string]int{}
			forEachOutcome(n, func(choices []int) {
				intn, used := scriptedIntn(t, n, choices)
				a, b, err := events.SplitTeams(ids, intn)
				if err != nil {
					t.Fatalf("SplitTeams(%v): unexpected error: %v", choices, err)
				}
				if used() != n-1 {
					t.Fatalf("SplitTeams took %d random numbers, want %d", used(), n-1)
				}
				requireSplit(t, ids, a, b)
				teamA := slices.Clone(a)
				slices.Sort(teamA)
				counts[fmt.Sprint(teamA)]++
			})

			splits := binomial(n, n/2)
			if len(counts) != splits {
				t.Fatalf("distinct splits = %d, want %d", len(counts), splits)
			}
			each := factorial(n) / splits
			for split, got := range counts {
				if got != each {
					t.Fatalf("split with team A %s came out %d times, want %d (every split equally often)", split, got, each)
				}
			}
		})
	}
}

func TestSplitTeamsRefusals(t *testing.T) {
	t.Parallel()
	ids := []int64{1, 2, 3, 4}

	t.Run("a failure of the random source is returned", func(t *testing.T) {
		t.Parallel()
		errSource := errors.New("test: no randomness")
		_, _, err := events.SplitTeams(ids, func(int) (int, error) { return 0, errSource })
		if !errors.Is(err, errSource) {
			t.Fatalf("SplitTeams error = %v, want the source failure", err)
		}
	})

	t.Run("a number out of range from the random source is an error, not a panic", func(t *testing.T) {
		t.Parallel()
		for _, v := range []int{-1, 4} {
			if _, _, err := events.SplitTeams(ids, func(int) (int, error) { return v, nil }); err == nil {
				t.Fatalf("SplitTeams with the random number %d: no error, want one", v)
			}
		}
	})

	t.Run("the input is not changed", func(t *testing.T) {
		t.Parallel()
		in := slices.Clone(ids)
		if _, _, err := events.SplitTeams(in, events.CryptoIntn); err != nil {
			t.Fatalf("SplitTeams: unexpected error: %v", err)
		}
		if !slices.Equal(in, ids) {
			t.Fatalf("input after SplitTeams = %v, want %v", in, ids)
		}
	})
}

// TestCryptoIntn covers the random source of the production service (REQ-T026): every number is
// in range, and each value comes out.
func TestCryptoIntn(t *testing.T) {
	t.Parallel()
	for _, n := range []int{1, 2, 3, 50} {
		seen := map[int]bool{}
		for range 2000 {
			v, err := events.CryptoIntn(n)
			if err != nil {
				t.Fatalf("CryptoIntn(%d): unexpected error: %v", n, err)
			}
			if v < 0 || v >= n {
				t.Fatalf("CryptoIntn(%d) = %d, want a number from 0 to %d", n, v, n-1)
			}
			seen[v] = true
		}
		if len(seen) != n {
			t.Fatalf("CryptoIntn(%d) gave %d distinct values in 2000 calls, want %d", n, len(seen), n)
		}
	}
}
