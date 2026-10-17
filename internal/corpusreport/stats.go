package main

import (
	"fmt"
	"math/big"
	"sort"
	"strings"
)

// Figures are exact. A rate is a count of co-owned roots over a count of
// roots and is kept as its two counts; medians and ratios are big.Rat. A
// decimal is printed only beside the exact value, never instead of it.
// Reused from candidate/corpus-report at e6793a69 after inspection.

// Frac is a ratio of two counts, kept unreduced so its counts can be read.
type Frac struct{ Num, Den int64 }

func (f Frac) Rat() *big.Rat { return big.NewRat(f.Num, f.Den) }

func (f Frac) String() string { return fmt.Sprintf("%d/%d", f.Num, f.Den) }

// median is the median of exact values: the middle one, or the mean of the
// two middle ones. It is undefined for no values.
func median(vs []*big.Rat) (*big.Rat, bool) {
	if len(vs) == 0 {
		return nil, false
	}
	s := append([]*big.Rat(nil), vs...)
	sort.Slice(s, func(i, j int) bool { return s[i].Cmp(s[j]) < 0 })
	n := len(s)
	if n%2 == 1 {
		return new(big.Rat).Set(s[n/2]), true
	}
	m := new(big.Rat).Add(s[n/2-1], s[n/2])
	return m.Quo(m, big.NewRat(2, 1)), true
}

// Obs is one observation a median is taken over: its exact value, the
// repository or target it is, and its value as the tables print it.
type Obs struct {
	Label string
	V     *big.Rat
	Shown string
}

// medianObs is the median of labelled observations, with the observation or
// observations it is read from: the middle one for an odd count, the two
// middle ones, whose arithmetic mean it is, for an even count. Ties keep
// their input order. The value is exact; display rounding is applied only
// where it is printed.
func medianObs(os []Obs) (*big.Rat, []Obs) {
	if len(os) == 0 {
		return nil, nil
	}
	s := append([]Obs(nil), os...)
	sort.SliceStable(s, func(i, j int) bool { return s[i].V.Cmp(s[j].V) < 0 })
	n := len(s)
	if n%2 == 1 {
		return new(big.Rat).Set(s[n/2].V), []Obs{s[n/2]}
	}
	m := new(big.Rat).Add(s[n/2-1].V, s[n/2].V)
	return m.Quo(m, big.NewRat(2, 1)), []Obs{s[n/2-1], s[n/2]}
}

// middles prints the observations a median is read from.
func middles(os []Obs) string {
	parts := make([]string, len(os))
	for i, o := range os {
		parts[i] = o.Label + " " + o.Shown
	}
	return strings.Join(parts, "; ")
}

// extremes is the least and greatest of exact values.
func extremes(vs []*big.Rat) (lo, hi *big.Rat) {
	for _, v := range vs {
		if lo == nil || v.Cmp(lo) < 0 {
			lo = v
		}
		if hi == nil || v.Cmp(hi) > 0 {
			hi = v
		}
	}
	return lo, hi
}

// band is §14.2's band for a rate: "< 10%" rare, "10% – 25%" inconclusive,
// "> 25%" common. Both boundaries belong to the inconclusive band, the only
// one written with them. The comparison is exact: a value is banded from
// what it is, never from what it prints as.
func band(r *big.Rat) string {
	switch {
	case r.Cmp(big.NewRat(1, 10)) < 0:
		return "rare"
	case r.Cmp(big.NewRat(1, 4)) > 0:
		return "common"
	}
	return "inconclusive"
}

// pct prints an exact value as a percentage to two decimal places.
func pct(r *big.Rat) string {
	return new(big.Rat).Mul(r, big.NewRat(100, 1)).FloatString(2) + "%"
}

// dec prints an exact value to four decimal places.
func dec(r *big.Rat) string { return r.FloatString(4) }

// exact prints a reduced exact value.
func exact(r *big.Rat) string { return r.RatString() }

// minSensitivity is §14.2's "Where fewer than four repositories have the
// quantity defined, the check reports `N/A` with the stratum's size".
const minSensitivity = 4
