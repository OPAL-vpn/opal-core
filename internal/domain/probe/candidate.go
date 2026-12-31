package probe

import (
	"cmp"
	"slices"
	"time"

	"github.com/OPAL-vpn/opal-core/internal/domain/subscription"
)

// Candidate is a profile on its way through a pipeline, together with the
// latest measurements made through it.
type Candidate struct {
	profile subscription.Profile
	// request is what HTTP asked for and Repeat asks for again. The zero value
	// means there was no request yet.
	request Request
	sent    int
	// times holds the requests that succeeded.
	times []time.Duration
}

// Profile returns the profile that is being judged.
func (c Candidate) Profile() subscription.Profile { return c.profile }

// Loss returns the share of requests that failed, from 0 to 1. Without
// measurements it is 0.
func (c Candidate) Loss() float64 {
	if c.sent == 0 {
		return 0
	}

	return float64(c.sent-len(c.times)) / float64(c.sent)
}

// Median returns the median time of the requests that succeeded, and false if
// there were none.
func (c Candidate) Median() (time.Duration, bool) {
	if len(c.times) == 0 {
		return 0, false
	}

	sorted := slices.Sorted(slices.Values(c.times))
	middle := len(sorted) / 2

	if len(sorted)%2 == 1 {
		return sorted[middle], true
	}

	return (sorted[middle-1] + sorted[middle]) / 2, true
}

// Order compares two candidates the way slices.SortFunc expects: a negative
// result puts a before b.
type Order func(a, b Candidate) int

// ByMedian puts the fastest first. Between equally fast candidates the one that
// loses less wins; a candidate without a single success goes last.
func ByMedian(a, b Candidate) int {
	fastA, okA := a.Median()
	fastB, okB := b.Median()

	switch {
	case okA && !okB:
		return -1
	case !okA && okB:
		return 1
	}

	return cmp.Or(cmp.Compare(fastA, fastB), cmp.Compare(a.Loss(), b.Loss()))
}
